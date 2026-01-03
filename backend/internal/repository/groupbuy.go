package repository

import (
	"sushi-backend/internal/model"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/gosimple/slug"
	_ "github.com/lib/pq"
)

// GroupBuyRepository 拼团仓储（PostgreSQL实现）
type GroupBuyRepository struct {
	db *sql.DB
}

func NewGroupBuyRepository(db *sql.DB) *GroupBuyRepository {
	return &GroupBuyRepository{db: db}
}

func (r *GroupBuyRepository) Create(req *model.CreateGroupBuyRequest, orderID int64, userID, userName string, productName string) (*model.GroupBuy, error) {
	// 生成唯一的8位邀请码
	code := r.generateCode()

	now := time.Now()
	expiresAt := now.Add(time.Duration(req.DurationMinutes) * time.Minute)

	// 查询产品的多语言名称和原价
	var titleJSON []byte
	var originalPrice float64
	err := r.db.QueryRow("SELECT name, original_price FROM products WHERE id = $1", req.ProductID).Scan(&titleJSON, &originalPrice)
	if err != nil || titleJSON == nil {
		// 如果查询失败，使用默认值
		titleJSON = []byte(`{"zh":"` + productName + `","de":"` + productName + `","en":"` + productName + `"}`)
		if originalPrice == 0 {
			originalPrice = req.Price * 1.2 // 默认加价20%
		}
	}

	groupBuy := &model.GroupBuy{
		Code:            code,
		OrderID:         orderID,
		ProductID:       req.ProductID,
		ProductName:     productName,
		InitiatorUserID: userID,
		TargetQuantity:  req.TargetQuantity,
		CurrentQuantity: 1,
		Price:           req.Price,
		OriginalPrice:   originalPrice,
		ExpiresAt:       expiresAt,
		Status:          model.GroupBuyStatusPending,
		CreatedAt:       now,
	}

	err = r.db.QueryRow(`
		INSERT INTO group_buys (share_code, order_id, product_id, initiator_user_id, title,
			required_participants, current_participants, price, original_price, expires_at, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id
	`, code, orderID, req.ProductID, userID, titleJSON, req.TargetQuantity, 1, 
		req.Price, originalPrice, expiresAt, model.GroupBuyStatusPending, now).Scan(&groupBuy.ID)

	if err != nil {
		return nil, err
	}

	// 添加发起人为参与者
	_, err = r.db.Exec(`
		INSERT INTO group_buy_participants (group_buy_id, user_id, user_name, order_id, joined_at, status)
		VALUES ($1, $2, $3, $4, NOW(), 'pending')
	`, groupBuy.ID, userID, userName, orderID)

	if err != nil {
		return nil, err
	}

	return groupBuy, nil
}

func (r *GroupBuyRepository) generateCode() string {
	for {
		code := slug.Make(uuid.New().String()[:8])
		if len(code) > 8 {
			code = code[:8]
		}
		// 检查码是否已存在
		var count int
		r.db.QueryRow("SELECT COUNT(*) FROM group_buys WHERE share_code = $1", code).Scan(&count)
		if count == 0 {
			return code
		}
	}
}

func (r *GroupBuyRepository) FindByID(id int64) *model.GroupBuy {
	gb := &model.GroupBuy{}

	var successAt sql.NullTime
	err := r.db.QueryRow(`
		SELECT id, share_code, order_id, product_id, initiator_user_id, title,
			required_participants, current_participants, price, expires_at, status, created_at, completed_at
		FROM group_buys WHERE id = $1
	`, id).Scan(
		&gb.ID, &gb.Code, &gb.OrderID, &gb.ProductID, &gb.InitiatorUserID, &gb.ProductName, 
		&gb.TargetQuantity, &gb.CurrentQuantity, &gb.Price, &gb.ExpiresAt, &gb.Status, &gb.CreatedAt, &successAt,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	if successAt.Valid {
		gb.SuccessAt = &successAt.Time
	}

	return gb
}

func (r *GroupBuyRepository) FindByCode(code string) *model.GroupBuy {
	gb := &model.GroupBuy{}

	var successAt sql.NullTime
	err := r.db.QueryRow(`
		SELECT id, share_code, order_id, product_id, initiator_user_id, title,
			required_participants, current_participants, price, expires_at, status, created_at, completed_at
		FROM group_buys WHERE share_code = $1
	`, code).Scan(
		&gb.ID, &gb.Code, &gb.OrderID, &gb.ProductID, &gb.InitiatorUserID, &gb.ProductName, 
		&gb.TargetQuantity, &gb.CurrentQuantity, &gb.Price, &gb.ExpiresAt, &gb.Status, &gb.CreatedAt, &successAt,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	if successAt.Valid {
		gb.SuccessAt = &successAt.Time
	}

	return gb
}

func (r *GroupBuyRepository) FindByUser(userID string) ([]*model.GroupBuy, error) {
	rows, err := r.db.Query(`
		SELECT DISTINCT gb.id, gb.share_code, gb.order_id, gb.product_id, gb.initiator_user_id, gb.title,
			gb.required_participants, gb.current_participants, gb.price, gb.expires_at, gb.status, 
			gb.created_at, gb.completed_at
		FROM group_buys gb
		JOIN group_buy_participants p ON gb.id = p.group_buy_id
		WHERE p.user_id = $1
		ORDER BY gb.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groupBuys []*model.GroupBuy
	for rows.Next() {
		gb := &model.GroupBuy{}
		var successAt sql.NullTime
		if err := rows.Scan(
			&gb.ID, &gb.Code, &gb.OrderID, &gb.ProductID, &gb.InitiatorUserID, &gb.ProductName, 
			&gb.TargetQuantity, &gb.CurrentQuantity, &gb.Price, &gb.ExpiresAt, &gb.Status, 
			&gb.CreatedAt, &successAt,
		); err != nil {
			return nil, err
		}
		if successAt.Valid {
			gb.SuccessAt = &successAt.Time
		}
		groupBuys = append(groupBuys, gb)
	}

	return groupBuys, nil
}

func (r *GroupBuyRepository) FindExpiredActive() ([]*model.GroupBuy, error) {
	rows, err := r.db.Query(`
		SELECT id, share_code, order_id, product_id, initiator_user_id, title,
			required_participants, current_participants, price, expires_at, status, created_at, completed_at
		FROM group_buys 
		WHERE status IN ('ACTIVE', 'PENDING') AND expires_at < NOW()
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groupBuys []*model.GroupBuy
	for rows.Next() {
		gb := &model.GroupBuy{}
		var successAt sql.NullTime
		if err := rows.Scan(
			&gb.ID, &gb.Code, &gb.OrderID, &gb.ProductID, &gb.InitiatorUserID, &gb.ProductName, 
			&gb.TargetQuantity, &gb.CurrentQuantity, &gb.Price, &gb.ExpiresAt, &gb.Status, 
			&gb.CreatedAt, &successAt,
		); err != nil {
			return nil, err
		}
		if successAt.Valid {
			gb.SuccessAt = &successAt.Time
		}
		groupBuys = append(groupBuys, gb)
	}

	return groupBuys, nil
}

func (r *GroupBuyRepository) Join(groupBuyID int64, userID, userName string, orderID int64, paymentStatus string) (*model.GroupBuyParticipant, error) {
	// 检查是否已满
	var current, target int
	err := r.db.QueryRow(`
		SELECT current_participants, required_participants FROM group_buys WHERE id = $1
	`, groupBuyID).Scan(&current, &target)
	if err == sql.ErrNoRows {
		return nil, ErrGroupBuyNotFound
	}
	if err != nil {
		return nil, err
	}
	if current >= target {
		return nil, ErrGroupBuyFull
	}

	// 检查用户是否已参与
	var count int
	r.db.QueryRow(`
		SELECT COUNT(*) FROM group_buy_participants WHERE group_buy_id = $1 AND user_id = $2
	`, groupBuyID, userID).Scan(&count)
	if count > 0 {
		return nil, ErrGroupBuyAlreadyJoined
	}

	// 添加参与者
	_, err = r.db.Exec(`
		INSERT INTO group_buy_participants (group_buy_id, user_id, user_name, order_id, joined_at, status)
		VALUES ($1, $2, $3, $4, NOW(), $5)
	`, groupBuyID, userID, userName, orderID, paymentStatus)
	if err != nil {
		return nil, err
	}

	// 更新参与人数
	_, err = r.db.Exec(`
		UPDATE group_buys SET current_participants = current_participants + 1 WHERE id = $1
	`, groupBuyID)
	if err != nil {
		return nil, err
	}

	// 检查是否成团
	var newCurrent int
	r.db.QueryRow(`
		SELECT current_participants FROM group_buys WHERE id = $1
	`, groupBuyID).Scan(&newCurrent)
	
	if newCurrent >= target {
		now := time.Now()
		r.db.Exec(`
			UPDATE group_buys SET status = $1, completed_at = $2 WHERE id = $3
		`, model.GroupBuyStatusSuccess, now, groupBuyID)
	}

	return &model.GroupBuyParticipant{
		GroupBuyID:    groupBuyID,
		UserID:        userID,
		UserName:      userName,
		OrderID:       orderID,
		JoinedAt:      time.Now(),
		PaymentStatus: paymentStatus,
	}, nil
}

func (r *GroupBuyRepository) UpdateParticipantPayment(groupBuyID int64, userID string, status string) error {
	_, err := r.db.Exec(`
		UPDATE group_buy_participants SET status = $1 WHERE group_buy_id = $2 AND user_id = $3
	`, status, groupBuyID, userID)
	return err
}

func (r *GroupBuyRepository) UpdateStatus(groupBuyID int64, status model.GroupBuyStatus) error {
	if status == model.GroupBuyStatusSuccess {
		_, err := r.db.Exec(`
			UPDATE group_buys SET status = $1, completed_at = NOW() WHERE id = $2
		`, status, groupBuyID)
		return err
	}
	
	_, err := r.db.Exec(`
		UPDATE group_buys SET status = $1 WHERE id = $2
	`, status, groupBuyID)
	return err
}

func (r *GroupBuyRepository) GetParticipants(groupBuyID int64) ([]*model.GroupBuyParticipant, error) {
	rows, err := r.db.Query( `
		SELECT id, group_buy_id, user_id, user_name, order_id, is_initiator, joined_at, status
		FROM group_buy_participants WHERE group_buy_id = $1 ORDER BY joined_at ASC
	`, groupBuyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var participants []*model.GroupBuyParticipant
	for rows.Next() {
		p := &model.GroupBuyParticipant{}
		if err := rows.Scan(
			&p.ID, &p.GroupBuyID, &p.UserID, &p.UserName, &p.OrderID, 
			&p.JoinedAt, &p.PaymentStatus,
		); err != nil {
			return nil, err
		}
		participants = append(participants, p)
	}

	return participants, nil
}

func (r *GroupBuyRepository) GetStats() (total, active, success int, err error) {
	err = r.db.QueryRow(`
		SELECT 
			COUNT(*) as total,
			SUM(CASE WHEN status IN ('ACTIVE', 'PENDING') THEN 1 ELSE 0 END) as active,
			SUM(CASE WHEN status = 'SUCCESS' THEN 1 ELSE 0 END) as success
		FROM group_buys
	`).Scan(&total, &active, &success)
	return
}
