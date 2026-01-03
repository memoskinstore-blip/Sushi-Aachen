package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"sushi-backend/internal/model"
)

// PaymentMethodRepository 支付方式数据访问
type PaymentMethodRepository struct {
	db *sql.DB
}

// NewPaymentMethodRepository 创建支付方式Repository
func NewPaymentMethodRepository(db *sql.DB) *PaymentMethodRepository {
	return &PaymentMethodRepository{db: db}
}

// InitDB 初始化数据库表
func (r *PaymentMethodRepository) InitDB() error {
	query := `
		CREATE TABLE IF NOT EXISTS payment_methods (
			id BIGSERIAL PRIMARY KEY,
			payment_type VARCHAR(100) NOT NULL UNIQUE,
			name JSONB NOT NULL DEFAULT '{}',
			description JSONB,
			icon VARCHAR(100),
			display_order INTEGER DEFAULT 0,
			is_enabled BOOLEAN DEFAULT false,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`
	_, err := r.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create payment_methods table: %w", err)
	}

	// 检查是否已有数据，如果没有则插入默认值
	var count int
	err = r.db.QueryRow("SELECT COUNT(*) FROM payment_methods").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to count payment methods: %w", err)
	}

	if count == 0 {
		defaultMethods := model.GetDefaultPaymentMethods()
		for _, m := range defaultMethods {
			_, err := r.db.Exec(`
				INSERT INTO payment_methods (payment_type, name, description, icon, display_order, is_enabled)
				VALUES ($1, $2, $3, $4, $5, $6)
			`, m.PaymentType, m.Name, m.Description, m.Icon, m.DisplayOrder, m.IsEnabled)
			if err != nil {
				return fmt.Errorf("failed to insert default payment method: %w", err)
			}
		}
	}

	return nil
}

// List 获取所有支付方式
func (r *PaymentMethodRepository) List() ([]model.PaymentMethodConfig, error) {
	query := `
		SELECT id, payment_type, name, description, icon, display_order, is_enabled, created_at, updated_at
		FROM payment_methods
		ORDER BY display_order ASC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query payment methods: %w", err)
	}
	defer rows.Close()

	var methods []model.PaymentMethodConfig
	for rows.Next() {
		var m model.PaymentMethodConfig
		var nameJSON, descJSON []byte
		err := rows.Scan(
			&m.ID, &m.PaymentType, &nameJSON, &descJSON, &m.Icon,
			&m.DisplayOrder, &m.IsEnabled, &m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan payment method: %w", err)
		}

		if nameJSON != nil {
			m.Name = nameJSON
		}
		if descJSON != nil {
			m.Description = descJSON
		}

		methods = append(methods, m)
	}

	return methods, nil
}

// GetEnabled 获取已启用的支付方式
func (r *PaymentMethodRepository) GetEnabled() ([]model.PaymentMethodConfig, error) {
	query := `
		SELECT id, payment_type, name, description, icon, display_order, is_enabled, created_at, updated_at
		FROM payment_methods
		WHERE is_enabled = true
		ORDER BY display_order ASC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query enabled payment methods: %w", err)
	}
	defer rows.Close()

	var methods []model.PaymentMethodConfig
	for rows.Next() {
		var m model.PaymentMethodConfig
		var nameJSON, descJSON []byte
		err := rows.Scan(
			&m.ID, &m.PaymentType, &nameJSON, &descJSON, &m.Icon,
			&m.DisplayOrder, &m.IsEnabled, &m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan payment method: %w", err)
		}

		if nameJSON != nil {
			m.Name = nameJSON
		}
		if descJSON != nil {
			m.Description = descJSON
		}

		methods = append(methods, m)
	}

	return methods, nil
}

// GetByID 根据ID获取支付方式
func (r *PaymentMethodRepository) GetByID(id int64) (*model.PaymentMethodConfig, error) {
	query := `
		SELECT id, payment_type, name, description, icon, display_order, is_enabled, created_at, updated_at
		FROM payment_methods
		WHERE id = $1
	`

	var m model.PaymentMethodConfig
	var nameJSON, descJSON []byte
	err := r.db.QueryRow(query, id).Scan(
		&m.ID, &m.PaymentType, &nameJSON, &descJSON, &m.Icon,
		&m.DisplayOrder, &m.IsEnabled, &m.CreatedAt, &m.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get payment method: %w", err)
	}

	if nameJSON != nil {
		m.Name = nameJSON
	}
	if descJSON != nil {
		m.Description = descJSON
	}

	return &m, nil
}

// GetByType 根据类型获取支付方式
func (r *PaymentMethodRepository) GetByType(paymentType string) (*model.PaymentMethodConfig, error) {
	query := `
		SELECT id, payment_type, name, description, icon, display_order, is_enabled, created_at, updated_at
		FROM payment_methods
		WHERE payment_type = $1
	`

	var m model.PaymentMethodConfig
	var nameJSON, descJSON []byte
	err := r.db.QueryRow(query, paymentType).Scan(
		&m.ID, &m.PaymentType, &nameJSON, &descJSON, &m.Icon,
		&m.DisplayOrder, &m.IsEnabled, &m.CreatedAt, &m.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get payment method: %w", err)
	}

	if nameJSON != nil {
		m.Name = nameJSON
	}
	if descJSON != nil {
		m.Description = descJSON
	}

	return &m, nil
}

// Create 创建支付方式
func (r *PaymentMethodRepository) Create(req *model.PaymentMethodRequest) (*model.PaymentMethodConfig, error) {
	query := `
		INSERT INTO payment_methods (payment_type, name, description, icon, display_order, is_enabled)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, payment_type, name, description, icon, display_order, is_enabled, created_at, updated_at
	`

	var m model.PaymentMethodConfig
	var nameJSON, descJSON []byte
	err := r.db.QueryRow(query,
		req.PaymentType, req.Name, req.Description, req.Icon, req.DisplayOrder, req.IsEnabled,
	).Scan(
		&m.ID, &m.PaymentType, &nameJSON, &descJSON, &m.Icon,
		&m.DisplayOrder, &m.IsEnabled, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment method: %w", err)
	}

	if nameJSON != nil {
		m.Name = nameJSON
	}
	if descJSON != nil {
		m.Description = descJSON
	}

	return &m, nil
}

// Update 更新支付方式
func (r *PaymentMethodRepository) Update(id int64, req *model.PaymentMethodRequest) (*model.PaymentMethodConfig, error) {
	query := `
		UPDATE payment_methods
		SET payment_type = $1, name = $2, description = $3, icon = $4, display_order = $5, is_enabled = $6
		WHERE id = $7
		RETURNING id, payment_type, name, description, icon, display_order, is_enabled, created_at, updated_at
	`

	var m model.PaymentMethodConfig
	var nameJSON, descJSON []byte
	err := r.db.QueryRow(query,
		req.PaymentType, req.Name, req.Description, req.Icon, req.DisplayOrder, req.IsEnabled, id,
	).Scan(
		&m.ID, &m.PaymentType, &nameJSON, &descJSON, &m.Icon,
		&m.DisplayOrder, &m.IsEnabled, &m.CreatedAt, &m.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update payment method: %w", err)
	}

	if nameJSON != nil {
		m.Name = nameJSON
	}
	if descJSON != nil {
		m.Description = descJSON
	}

	return &m, nil
}

// ToggleEnabled 切换启用状态
func (r *PaymentMethodRepository) ToggleEnabled(id int64) (bool, error) {
	query := `
		UPDATE payment_methods
		SET is_enabled = NOT is_enabled, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING is_enabled
	`

	var isEnabled bool
	err := r.db.QueryRow(query, id).Scan(&isEnabled)
	if err == sql.ErrNoRows {
		return false, fmt.Errorf("payment method not found")
	}
	if err != nil {
		return false, fmt.Errorf("failed to toggle payment method: %w", err)
	}

	return isEnabled, nil
}

// Delete 删除支付方式
func (r *PaymentMethodRepository) Delete(id int64) error {
	query := `DELETE FROM payment_methods WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete payment method: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("payment method not found")
	}

	return nil
}

// Reorder 重新排序
func (r *PaymentMethodRepository) Reorder(ids []int64) error {
	for i, id := range ids {
		query := `UPDATE payment_methods SET display_order = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
		_, err := r.db.Exec(query, i+1, id)
		if err != nil {
			return fmt.Errorf("failed to reorder payment methods: %w", err)
		}
	}
	return nil
}

// Exists 检查支付方式是否存在
func (r *PaymentMethodRepository) Exists(paymentType string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM payment_methods WHERE payment_type = $1)`
	var exists bool
	err := r.db.QueryRow(query, paymentType).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check payment method existence: %w", err)
	}
	return exists, nil
}

// Count 获取支付方式数量
func (r *PaymentMethodRepository) Count() (int, error) {
	query := `SELECT COUNT(*) FROM payment_methods`
	var count int
	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count payment methods: %w", err)
	}
	return count, nil
}

// BuildNameJSON 构建多语言名称JSON
func BuildNameJSON(zh, de, en string) json.RawMessage {
	result := make(map[string]string)
	if zh != "" {
		result["zh"] = zh
	}
	if de != "" {
		result["de"] = de
	}
	if en != "" {
		result["en"] = en
	}
	if len(result) == 0 {
		return nil
	}
	data, _ := json.Marshal(result)
	return data
}

// ValidatePaymentType 验证支付类型
func ValidatePaymentType(paymentType string) bool {
	validTypes := []string{"paypal", "cash", "wechat", "alipay", "stripe", "credit-card", "bank"}
	for _, t := range validTypes {
		if strings.EqualFold(t, paymentType) {
			return true
		}
	}
	return false
}

// ParseID 从字符串解析ID
func ParseID(idStr string) (int64, error) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid ID format: %s", idStr)
	}
	return id, nil
}