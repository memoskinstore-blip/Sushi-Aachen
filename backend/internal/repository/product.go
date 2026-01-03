package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sushi-backend/internal/model"
	"time"

	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

// UpdateProductRequest 更新商品请求
type UpdateProductRequest struct {
	Name            map[string]string `json:"name"`
	Description     map[string]string `json:"description"`
	OriginalPrice   *float64          `json:"original_price"`
	SeckillPrice    *float64          `json:"seckill_price"`
	Stock           *int              `json:"stock"`
	ActivityType    string            `json:"activity_type"`
	ActivityEndTime *time.Time        `json:"activity_end_time"`
	Images          []string          `json:"images"`
}

// ProductRepository 商品仓储
type ProductRepository struct {
	db *sql.DB
}

// NewProductRepository 创建商品仓储
func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// InitDB 初始化商品表
func (r *ProductRepository) InitDB() error {
	createSQL := `
	CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		name JSONB NOT NULL,
		description JSONB,
		original_price DECIMAL(10,2) NOT NULL,
		seckill_price DECIMAL(10,2),
		stock_status VARCHAR(32) NOT NULL DEFAULT 'available',
		activity_type VARCHAR(32) NOT NULL DEFAULT 'none',
		activity_end_time TIMESTAMP NULL,
		stock INT NOT NULL DEFAULT 0,
		images JSONB,
		is_active BOOLEAN DEFAULT TRUE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := r.db.Exec(createSQL)
	if err != nil {
		return err
	}

	// 创建索引
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_products_stock_status ON products(stock_status)`,
		`CREATE INDEX IF NOT EXISTS idx_products_activity_type ON products(activity_type)`,
		`CREATE INDEX IF NOT EXISTS idx_products_is_active ON products(is_active)`,
		`CREATE INDEX IF NOT EXISTS idx_products_activity_active ON products(activity_type, is_active, activity_end_time)`,
		`CREATE INDEX IF NOT EXISTS idx_products_created_desc ON products(created_at DESC)`,
	}
	for _, idx := range indexes {
		_, err = r.db.Exec(idx)
		if err != nil {
			return err
		}
	}

	// 创建更新时间 trigger
	_, err = r.db.Exec(`
		CREATE OR REPLACE FUNCTION update_products_timestamp()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = CURRENT_TIMESTAMP;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql
	`)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(`DROP TRIGGER IF EXISTS products_updated ON products`)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(`
		CREATE TRIGGER products_updated
		BEFORE UPDATE ON products
		FOR EACH ROW
		EXECUTE FUNCTION update_products_timestamp()
	`)
	return err
}

// Create 创建商品
func (r *ProductRepository) Create(nameJSON, descJSON []byte, originalPrice float64, seckillPrice *float64, stockStatus, activityType string, activityEndTime *time.Time, stock int, imagesJSON []byte) (*model.Product, error) {
	var id int
	err := r.db.QueryRow(`
		INSERT INTO products (name, description, original_price, seckill_price, stock_status, activity_type, activity_end_time, stock, images)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`, nameJSON, descJSON, originalPrice, seckillPrice, stockStatus, activityType, activityEndTime, stock, imagesJSON).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return r.GetByID(id)
}

// GetByID 根据ID获取商品
func (r *ProductRepository) GetByID(productID int) (*model.Product, error) {
	var product model.Product
	var nameJSON, descJSON, imagesJSON []byte

	err := r.db.QueryRow(`
		SELECT id, name, description, original_price, seckill_price,
			stock_status, activity_type, activity_end_time, stock, images
		FROM products WHERE id = $1 AND is_active = TRUE
	`, productID).Scan(
		&product.ID, &nameJSON, &descJSON, &product.OriginalPrice,
		&product.SeckillPrice, &product.StockStatus, &product.ActivityType,
		&product.ActivityEndTime, &product.Stock, &imagesJSON,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	if err := parseJSON(nameJSON, &product.Name); err != nil {
		return nil, fmt.Errorf("failed to parse name: %w", err)
	}
	if descJSON != nil {
		if err := parseJSON(descJSON, &product.Description); err != nil {
			return nil, fmt.Errorf("failed to parse description: %w", err)
		}
	}
	if imagesJSON != nil {
		if err := json.Unmarshal(imagesJSON, &product.Images); err != nil {
			return nil, fmt.Errorf("failed to parse images: %w", err)
		}
	}

	return &product, nil
}

// GetByIDs 批量获取商品
func (r *ProductRepository) GetByIDs(productIDs []int) ([]*model.Product, error) {
	if len(productIDs) == 0 {
		return []*model.Product{}, nil
	}

	query := "SELECT id, name, description, original_price, seckill_price, stock_status, activity_type, activity_end_time, stock, images FROM products WHERE id = ANY($1) AND is_active = TRUE"

	rows, err := r.db.Query(query, pq.Array(productIDs))
	if err != nil {
		return nil, fmt.Errorf("failed to query products: %w", err)
	}
	defer rows.Close()

	var products []*model.Product
	for rows.Next() {
		var product model.Product
		var nameJSON, descJSON, imagesJSON []byte

		err := rows.Scan(
			&product.ID, &nameJSON, &descJSON, &product.OriginalPrice,
			&product.SeckillPrice, &product.StockStatus, &product.ActivityType,
			&product.ActivityEndTime, &product.Stock, &imagesJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}

		if err := parseJSON(nameJSON, &product.Name); err != nil {
			return nil, fmt.Errorf("failed to parse name: %w", err)
		}
		if descJSON != nil {
			if err := parseJSON(descJSON, &product.Description); err != nil {
				return nil, fmt.Errorf("failed to parse description: %w", err)
			}
		}
		if imagesJSON != nil {
			json.Unmarshal(imagesJSON, &product.Images)
		}

		products = append(products, &product)
	}

	return products, nil
}

// ListActive 获取所有商品（用于顾客端菜单）- 临时移除is_active过滤
func (r *ProductRepository) ListActive() ([]*model.Product, error) {
	query := `
		SELECT id, name, description, original_price, seckill_price,
			stock_status, activity_type, activity_end_time, stock, images
		FROM products
		ORDER BY id ASC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query products: %w", err)
	}
	defer rows.Close()

	var products []*model.Product
	for rows.Next() {
		var product model.Product
		var nameJSON, descJSON, imagesJSON []byte

		err := rows.Scan(
			&product.ID, &nameJSON, &descJSON, &product.OriginalPrice,
			&product.SeckillPrice, &product.StockStatus, &product.ActivityType,
			&product.ActivityEndTime, &product.Stock, &imagesJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}

		if err := parseJSON(nameJSON, &product.Name); err != nil {
			return nil, fmt.Errorf("failed to parse name: %w", err)
		}
		if descJSON != nil {
			if err := parseJSON(descJSON, &product.Description); err != nil {
				return nil, fmt.Errorf("failed to parse description: %w", err)
			}
		}
		if imagesJSON != nil {
			if err := json.Unmarshal(imagesJSON, &product.Images); err != nil {
				return nil, fmt.Errorf("failed to parse images: %w", err)
			}
		}

		products = append(products, &product)
	}

	return products, nil
}

// ListAdmin 管理员列表
func (r *ProductRepository) ListAdmin(page, pageSize int, category, activityType string) ([]*model.Product, int, error) {
	// 获取总数
	var total int
	var countArgs []interface{}
	countQuery := "SELECT COUNT(*) FROM products WHERE is_active = TRUE"
	if activityType != "" {
		countQuery += " AND activity_type = $1"
		countArgs = append(countArgs, activityType)
	}
	if err := r.db.QueryRow(countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := `
		SELECT id, name, description, original_price, seckill_price,
			stock_status, activity_type, activity_end_time, stock, images
		FROM products WHERE is_active = TRUE
	`
	args := []interface{}{}
	argIdx := 1

	if activityType != "" {
		query += fmt.Sprintf(" AND activity_type = $%d", argIdx)
		args = append(args, activityType)
		argIdx++
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []*model.Product
	for rows.Next() {
		var product model.Product
		var nameJSON, descJSON, imagesJSON []byte

		err := rows.Scan(
			&product.ID, &nameJSON, &descJSON, &product.OriginalPrice,
			&product.SeckillPrice, &product.StockStatus, &product.ActivityType,
			&product.ActivityEndTime, &product.Stock, &imagesJSON,
		)
		if err != nil {
			return nil, 0, err
		}

		parseJSON(nameJSON, &product.Name)
		if descJSON != nil {
			parseJSON(descJSON, &product.Description)
		}
		if imagesJSON != nil {
			json.Unmarshal(imagesJSON, &product.Images)
		}
		products = append(products, &product)
	}

	return products, total, nil
}

// UpdateAdmin 管理员更新
func (r *ProductRepository) UpdateAdmin(id int, req *UpdateProductRequest) error {
	updates := []string{}
	args := []interface{}{}
	argIdx := 1

	if req.Name != nil {
		nameJSON, _ := json.Marshal(req.Name)
		updates = append(updates, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, nameJSON)
		argIdx++
	}
	if req.Description != nil {
		descJSON, _ := json.Marshal(req.Description)
		updates = append(updates, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, descJSON)
		argIdx++
	}
	if req.OriginalPrice != nil {
		updates = append(updates, fmt.Sprintf("original_price = $%d", argIdx))
		args = append(args, *req.OriginalPrice)
		argIdx++
	}
	if req.SeckillPrice != nil {
		updates = append(updates, fmt.Sprintf("seckill_price = $%d", argIdx))
		args = append(args, *req.SeckillPrice)
		argIdx++
	}
	if req.Stock != nil {
		updates = append(updates, fmt.Sprintf("stock = $%d", argIdx))
		args = append(args, *req.Stock)
		argIdx++
		if *req.Stock == 0 {
			updates = append(updates, "stock_status = 'sold_out'")
		} else {
			updates = append(updates, "stock_status = 'available'")
		}
	}
	if req.ActivityType != "" {
		updates = append(updates, fmt.Sprintf("activity_type = $%d", argIdx))
		args = append(args, req.ActivityType)
		argIdx++
	}
	if req.ActivityEndTime != nil {
		updates = append(updates, fmt.Sprintf("activity_end_time = $%d", argIdx))
		args = append(args, *req.ActivityEndTime)
		argIdx++
	}
	if req.Images != nil {
		imagesJSON, _ := json.Marshal(req.Images)
		updates = append(updates, fmt.Sprintf("images = $%d", argIdx))
		args = append(args, imagesJSON)
		argIdx++
	}

	if len(updates) == 0 {
		return nil
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE products SET %s WHERE id = $%d", joinStrings(updates, ", "), argIdx)
	_, err := r.db.Exec(query, args...)
	return err
}

// Delete 软删除
func (r *ProductRepository) Delete(id int) error {
	_, err := r.db.Exec("UPDATE products SET is_active = FALSE WHERE id = $1", id)
	return err
}

// SetActivity 设置活动
func (r *ProductRepository) SetActivity(id int, activityType string, endTime *time.Time, seckillPrice *float64) error {
	_, err := r.db.Exec(`
		UPDATE products SET activity_type = $1, activity_end_time = $2, seckill_price = $3
		WHERE id = $4
	`, activityType, endTime, seckillPrice, id)
	return err
}

// GetStats 获取统计
func (r *ProductRepository) GetStats() (total, active, outOfStock int, err error) {
	err = r.db.QueryRow("SELECT COUNT(*) FROM products WHERE is_active = TRUE").Scan(&total)
	if err != nil {
		return
	}
	err = r.db.QueryRow("SELECT COUNT(*) FROM products WHERE is_active = TRUE AND stock_status = 'available'").Scan(&active)
	if err != nil {
		return
	}
	err = r.db.QueryRow("SELECT COUNT(*) FROM products WHERE is_active = TRUE AND stock_status = 'sold_out'").Scan(&outOfStock)
	return
}

// DeductStock 扣减库存
func (r *ProductRepository) DeductStock(tx *sql.Tx, productID int, quantity int) error {
	result, err := tx.Exec(`
		UPDATE products SET stock = stock - $1 
		WHERE id = $2 AND stock >= $2
	`, quantity, productID, quantity)
	if err != nil {
		return fmt.Errorf("failed to deduct stock: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if affected == 0 {
		return fmt.Errorf("insufficient stock for product %d", productID)
	}

	return nil
}

// RestoreStock 恢复库存
func (r *ProductRepository) RestoreStock(tx *sql.Tx, productID int, quantity int) error {
	_, err := tx.Exec(`
		UPDATE products SET stock = stock + $1 
		WHERE id = $2
	`, quantity, productID)
	if err != nil {
		return fmt.Errorf("failed to restore stock: %w", err)
	}
	return nil
}

// HasStock 检查库存是否充足
func (r *ProductRepository) HasStock(productID int, quantity int) (bool, error) {
	var stock int
	err := r.db.QueryRow("SELECT stock FROM products WHERE id = $1", productID).Scan(&stock)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check stock: %w", err)
	}
	return stock >= quantity, nil
}

// GetByActivityType 根据活动类型获取商品
func (r *ProductRepository) GetByActivityType(activityType string) ([]*model.Product, error) {
	query := `
		SELECT id, name, description, original_price, seckill_price,
			stock_status, activity_type, activity_end_time, stock, images
		FROM products WHERE is_active = TRUE AND activity_type = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, activityType)
	if err != nil {
		return nil, fmt.Errorf("failed to query products: %w", err)
	}
	defer rows.Close()

	var products []*model.Product
	for rows.Next() {
		var product model.Product
		var nameJSON, descJSON, imagesJSON []byte

		err := rows.Scan(
			&product.ID, &nameJSON, &descJSON, &product.OriginalPrice,
			&product.SeckillPrice, &product.StockStatus, &product.ActivityType,
			&product.ActivityEndTime, &product.Stock, &imagesJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}

		if err := parseJSON(nameJSON, &product.Name); err != nil {
			return nil, fmt.Errorf("failed to parse name: %w", err)
		}
		if descJSON != nil {
			if err := parseJSON(descJSON, &product.Description); err != nil {
				return nil, fmt.Errorf("failed to parse description: %w", err)
			}
		}
		if imagesJSON != nil {
			if err := json.Unmarshal(imagesJSON, &product.Images); err != nil {
				return nil, fmt.Errorf("failed to parse images: %w", err)
			}
		}

		products = append(products, &product)
	}

	return products, nil
}

// BeginTx 开始数据库事务
func (r *ProductRepository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}

func parseJSON(data []byte, v interface{}) error {
	if data == nil || len(data) == 0 || string(data) == "{}" {
		return nil
	}
	return json.Unmarshal(data, v)
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}
