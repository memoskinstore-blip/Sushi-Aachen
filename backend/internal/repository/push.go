package repository

import (
	"sushi-backend/internal/model"
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

// PushRepository 推送订阅仓储（PostgreSQL实现）
type PushRepository struct {
	db *sql.DB
}

func NewPushRepository(db *sql.DB) *PushRepository {
	return &PushRepository{db: db}
}

func (r *PushRepository) Subscribe(userID string, req *model.PushSubscriptionRequest) (*model.PushSubscription, error) {
	// 检查用户是否已有订阅
	var existingID int64
	err := r.db.QueryRow(`
		SELECT id FROM push_subscriptions WHERE user_id = $1 OR endpoint = $2
	`, userID, req.Endpoint).Scan(&existingID)

	if err == nil && existingID > 0 {
		// 更新现有订阅
		_, err = r.db.Exec(`
			UPDATE push_subscriptions 
			SET p256dh = $1, auth = $2, updated_at = NOW(), user_id = COALESCE($3, user_id)
			WHERE id = $4
		`, req.Keys.P256dh, req.Keys.Auth, userID, existingID)
		if err != nil {
			return nil, err
		}
		sub := r.GetByID(existingID)
		return sub, nil
	}

	// 创建新订阅
	sub := &model.PushSubscription{
		UserID:   userID,
		Endpoint: req.Endpoint,
		P256dh:   req.Keys.P256dh,
		Auth:     req.Keys.Auth,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = r.db.QueryRow(`
		INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5)
		RETURNING id
	`, userID, req.Endpoint, req.Keys.P256dh, req.Keys.Auth, time.Now()).Scan(&sub.ID)

	if err != nil {
		return nil, err
	}

	return sub, nil
}

func (r *PushRepository) Unsubscribe(userID string) error {
	result, err := r.db.Exec(`
		DELETE FROM push_subscriptions WHERE user_id = $1
	`, userID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrSubscriptionNotFound
	}
	return nil
}

func (r *PushRepository) GetByUserID(userID string) *model.PushSubscription {
	sub := &model.PushSubscription{}

	err := r.db.QueryRow(`
		SELECT id, user_id, endpoint, p256dh, auth, created_at, updated_at
		FROM push_subscriptions WHERE user_id = $1
	`, userID).Scan(
		&sub.ID, &sub.UserID, &sub.Endpoint, &sub.P256dh, &sub.Auth, 
		&sub.CreatedAt, &sub.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	return sub
}

func (r *PushRepository) GetByID(id int64) *model.PushSubscription {
	sub := &model.PushSubscription{}

	err := r.db.QueryRow(`
		SELECT id, user_id, endpoint, p256dh, auth, created_at, updated_at
		FROM push_subscriptions WHERE id = $1
	`, id).Scan(
		&sub.ID, &sub.UserID, &sub.Endpoint, &sub.P256dh, &sub.Auth, 
		&sub.CreatedAt, &sub.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	return sub
}

func (r *PushRepository) ListAll() ([]*model.PushSubscription, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, endpoint, p256dh, auth, created_at, updated_at
		FROM push_subscriptions
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []*model.PushSubscription
	for rows.Next() {
		sub := &model.PushSubscription{}
		if err := rows.Scan(
			&sub.ID, &sub.UserID, &sub.Endpoint, &sub.P256dh, &sub.Auth, 
			&sub.CreatedAt, &sub.UpdatedAt,
		); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}

	return subs, nil
}

func (r *PushRepository) GetByIDs(ids []int64) ([]*model.PushSubscription, error) {
	if len(ids) == 0 {
		return []*model.PushSubscription{}, nil
	}

	rows, err := r.db.Query(`
		SELECT id, user_id, endpoint, p256dh, auth, created_at, updated_at
		FROM push_subscriptions WHERE id = ANY($1)
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := make([]*model.PushSubscription, 0)
	for rows.Next() {
		sub := &model.PushSubscription{}
		if err := rows.Scan(
			&sub.ID, &sub.UserID, &sub.Endpoint, &sub.P256dh, &sub.Auth, 
			&sub.CreatedAt, &sub.UpdatedAt,
		); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}

	return subs, nil
}

func (r *PushRepository) GetByUserIDs(userIDs []string) ([]*model.PushSubscription, error) {
	if len(userIDs) == 0 {
		return []*model.PushSubscription{}, nil
	}

	rows, err := r.db.Query(`
		SELECT id, user_id, endpoint, p256dh, auth, created_at, updated_at
		FROM push_subscriptions WHERE user_id = ANY($1)
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := make([]*model.PushSubscription, 0)
	for rows.Next() {
		sub := &model.PushSubscription{}
		if err := rows.Scan(
			&sub.ID, &sub.UserID, &sub.Endpoint, &sub.P256dh, &sub.Auth, 
			&sub.CreatedAt, &sub.UpdatedAt,
		); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}

	return subs, nil
}