package repository

import (
	"sushi-backend/internal/model"
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

// CouponRepository 优惠券仓储（PostgreSQL实现）
type CouponRepository struct {
	db *sql.DB
}

func NewCouponRepository(db *sql.DB) *CouponRepository {
	return &CouponRepository{db: db}
}

func (r *CouponRepository) Create(req *model.CreateCouponRequest, createdBy string) (*model.Coupon, error) {
	// 检查优惠券码是否存在
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM coupons WHERE code = $1", req.Code).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrCouponCodeExists
	}

	coupon := &model.Coupon{
		Code:           req.Code,
		Type:           req.Type,
		Value:          req.Value,
		MinOrderAmount: req.MinOrderAmount,
		MaxDiscount:    req.MaxDiscount,
		ValidFrom:      req.ValidFrom,
		ValidUntil:     req.ValidUntil,
		MaxUsage:       req.MaxUsage,
		CurrentUsage:   0,
		IsActive:       true,
		CreatedAt:      time.Now(),
		CreatedBy:      createdBy,
	}

	err = r.db.QueryRow(`
		INSERT INTO coupons (code, discount_type, discount_value, min_order_amount, max_discount, 
			valid_from, valid_until, usage_limit, is_active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`, coupon.Code, coupon.Type, coupon.Value, coupon.MinOrderAmount, coupon.MaxDiscount,
		coupon.ValidFrom, coupon.ValidUntil, coupon.MaxUsage, coupon.IsActive, coupon.CreatedAt).Scan(&coupon.ID)

	if err != nil {
		return nil, err
	}

	return coupon, nil
}

func (r *CouponRepository) FindByID(id int64) *model.Coupon {
	coupon := &model.Coupon{}

	err := r.db.QueryRow(`
		SELECT id, code, discount_type, discount_value, min_order_amount, max_discount,
			usage_limit, usage_count, valid_from, valid_until, is_active, created_at
		FROM coupons WHERE id = $1
	`, id).Scan(
		&coupon.ID, &coupon.Code, &coupon.Type, &coupon.Value, 
		&coupon.MinOrderAmount, &coupon.MaxDiscount, &coupon.MaxUsage, &coupon.CurrentUsage,
		&coupon.ValidFrom, &coupon.ValidUntil, &coupon.IsActive, &coupon.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	return coupon
}

func (r *CouponRepository) FindByCode(code string) *model.Coupon {
	coupon := &model.Coupon{}

	err := r.db.QueryRow(`
		SELECT id, code, discount_type, discount_value, min_order_amount, max_discount,
			usage_limit, usage_count, valid_from, valid_until, is_active, created_at
		FROM coupons WHERE code = $1
	`, code).Scan(
		&coupon.ID, &coupon.Code, &coupon.Type, &coupon.Value, 
		&coupon.MinOrderAmount, &coupon.MaxDiscount, &coupon.MaxUsage, &coupon.CurrentUsage,
		&coupon.ValidFrom, &coupon.ValidUntil, &coupon.IsActive, &coupon.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	return coupon
}

func (r *CouponRepository) List() ([]*model.Coupon, error) {
	rows, err := r.db.Query(`
		SELECT id, code, discount_type, discount_value, min_order_amount, max_discount,
			usage_limit, usage_count, valid_from, valid_until, is_active, created_at
		FROM coupons ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var coupons []*model.Coupon
	for rows.Next() {
		coupon := &model.Coupon{}
		if err := rows.Scan(
			&coupon.ID, &coupon.Code, &coupon.Type, &coupon.Value, 
			&coupon.MinOrderAmount, &coupon.MaxDiscount, &coupon.MaxUsage, &coupon.CurrentUsage,
			&coupon.ValidFrom, &coupon.ValidUntil, &coupon.IsActive, &coupon.CreatedAt,
		); err != nil {
			return nil, err
		}
		coupons = append(coupons, coupon)
	}

	return coupons, nil
}

func (r *CouponRepository) ListActive() ([]*model.Coupon, error) {
	now := time.Now()
	rows, err := r.db.Query(`
		SELECT id, code, discount_type, discount_value, min_order_amount, max_discount,
			usage_limit, usage_count, valid_from, valid_until, is_active, created_at
		FROM coupons WHERE is_active = true AND valid_from <= $1 AND valid_until >= $1
		ORDER BY created_at DESC
	`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var coupons []*model.Coupon
	for rows.Next() {
		coupon := &model.Coupon{}
		if err := rows.Scan(
			&coupon.ID, &coupon.Code, &coupon.Type, &coupon.Value, 
			&coupon.MinOrderAmount, &coupon.MaxDiscount, &coupon.MaxUsage, &coupon.CurrentUsage,
			&coupon.ValidFrom, &coupon.ValidUntil, &coupon.IsActive, &coupon.CreatedAt,
		); err != nil {
			return nil, err
		}
		coupons = append(coupons, coupon)
	}

	return coupons, nil
}

func (r *CouponRepository) Deactivate(id int64) error {
	_, err := r.db.Exec("UPDATE coupons SET is_active = false WHERE id = $1", id)
	return err
}

func (r *CouponRepository) ValidateForUser(code string, userID string) (*model.Coupon, error) {
	coupon := r.FindByCode(code)
	if coupon == nil {
		return nil, ErrCouponNotFound
	}

	now := time.Now()
	if !coupon.IsActive {
		return nil, ErrCouponInactive
	}
	if now.Before(coupon.ValidFrom) {
		return nil, ErrCouponNotYetValid
	}
	if now.After(coupon.ValidUntil) {
		return nil, ErrCouponExpired
	}
	if coupon.CurrentUsage >= coupon.MaxUsage {
		return nil, ErrCouponUsageLimit
	}

	// 检查用户是否已使用
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(*) FROM coupon_usages WHERE coupon_id = $1 AND user_id = $2
	`, coupon.ID, userID).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrCouponAlreadyUsed
	}

	return coupon, nil
}

func (r *CouponRepository) Use(couponID int64, userID string, orderID int64, discountAmount float64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 增加使用计数
	_, err = tx.Exec("UPDATE coupons SET usage_count = usage_count + 1 WHERE id = $1", couponID)
	if err != nil {
		return err
	}

	// 记录使用
	_, err = tx.Exec(`
		INSERT INTO coupon_usages (coupon_id, user_id, order_id, discount_amount, used_at)
		VALUES ($1, $2, $3, $4, NOW())
	`, couponID, userID, orderID, discountAmount)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *CouponRepository) Refund(couponID int64, userID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 减少使用计数
	_, err = tx.Exec("UPDATE coupons SET usage_count = usage_count - 1 WHERE id = $1 AND usage_count > 0", couponID)
	if err != nil {
		return err
	}

	// 删除使用记录
	_, err = tx.Exec(`
		DELETE FROM coupon_usages WHERE coupon_id = $1 AND user_id = $2
	`, couponID, userID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *CouponRepository) GetUsageStats(couponID int64) (totalUsed int, uniqueUsers int, err error) {
	err = r.db.QueryRow("SELECT usage_count FROM coupons WHERE id = $1", couponID).Scan(&totalUsed)
	if err != nil {
		return
	}
	err = r.db.QueryRow("SELECT COUNT(DISTINCT user_id) FROM coupon_usages WHERE coupon_id = $1", couponID).Scan(&uniqueUsers)
	return
}