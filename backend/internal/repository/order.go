package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sushi-backend/internal/model"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

// OrderRepository 订单仓储层
type OrderRepository struct {
	db          *sql.DB
	productRepo *ProductRepository
}

// NewOrderRepository 创建订单仓储
func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db:          db,
		productRepo: NewProductRepository(db),
	}
}

// InitDB 初始化数据库表
func (r *OrderRepository) InitDB() error {
	// 创建 orders 表 (PostgreSQL)
	ordersSQL := `
	CREATE TABLE IF NOT EXISTS orders (
		id BIGSERIAL PRIMARY KEY,
		order_no VARCHAR(32) UNIQUE NOT NULL,
		user_id VARCHAR(64) NOT NULL,
		status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
		payment_method VARCHAR(16) NOT NULL,
		total_amount DECIMAL(10,2) NOT NULL,
		original_amount DECIMAL(10,2) NOT NULL,
		discount_amount DECIMAL(10,2) DEFAULT 0,
		payment_intent_id VARCHAR(128),
		stripe_charge_id VARCHAR(128),
		paypal_order_id VARCHAR(128),
		transaction_id VARCHAR(128),
		customer_info JSONB NOT NULL,
		pickup_code VARCHAR(16),
		estimated_ready TIMESTAMP NULL,
		picked_up_at TIMESTAMP NULL,
		payment_expires_at TIMESTAMP NULL,
		note TEXT,
		group_buy_id BIGINT DEFAULT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		paid_at TIMESTAMP NULL,
		completed_at TIMESTAMP NULL
	)
	`
	_, err := r.db.Exec(ordersSQL)
	if err != nil {
		return fmt.Errorf("failed to create orders table: %w", err)
	}

	// 创建索引
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_order_no ON orders(order_no)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_payment_expires ON orders(payment_expires_at)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_group_buy ON orders(group_buy_id)`,
	}
	for _, idx := range indexes {
		_, err = r.db.Exec(idx)
		if err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	// 创建 order_items 表
	itemsSQL := `
	CREATE TABLE IF NOT EXISTS order_items (
		id BIGSERIAL PRIMARY KEY,
		order_id BIGINT NOT NULL,
		product_id INT NOT NULL,
		product_name JSONB NOT NULL,
		product_description JSONB,
		image_url VARCHAR(512),
		quantity INT NOT NULL,
		unit_price DECIMAL(10,2) NOT NULL,
		total_price DECIMAL(10,2) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
	)
	`
	_, err = r.db.Exec(itemsSQL)
	if err != nil {
		return fmt.Errorf("failed to create order_items table: %w", err)
	}

	// 创建 order_items 索引
	_, err = r.db.Exec(`CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id)`)
	if err != nil {
		return fmt.Errorf("failed to create order_items index: %w", err)
	}

	// 创建 invoices 表
	invoicesSQL := `
	CREATE TABLE IF NOT EXISTS invoices (
		id BIGSERIAL PRIMARY KEY,
		invoice_no VARCHAR(32) UNIQUE NOT NULL,
		order_id BIGINT NOT NULL,
		order_no VARCHAR(32) NOT NULL,
		user_id VARCHAR(64) NOT NULL,
		customer_name VARCHAR(128) NOT NULL,
		customer_email VARCHAR(128),
		customer_phone VARCHAR(32),
		subtotal DECIMAL(10,2) NOT NULL,
		tax_rate DECIMAL(5,2) NOT NULL DEFAULT 19.00,
		tax_amount DECIMAL(10,2) NOT NULL,
		total_amount DECIMAL(10,2) NOT NULL,
		payment_method VARCHAR(16) NOT NULL,
		paid_at TIMESTAMP NOT NULL,
		pdf_url VARCHAR(512),
		pdf_path VARCHAR(512),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err = r.db.Exec(invoicesSQL)
	if err != nil {
		return fmt.Errorf("failed to create invoices table: %w", err)
	}

	// 创建 invoices 索引
	invoiceIndexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_invoices_order_id ON invoices(order_id)`,
		`CREATE INDEX IF NOT EXISTS idx_invoices_user_id ON invoices(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_invoices_invoice_no ON invoices(invoice_no)`,
	}
	for _, idx := range invoiceIndexes {
		_, err = r.db.Exec(idx)
		if err != nil {
			return fmt.Errorf("failed to create invoice index: %w", err)
		}
	}

	// 创建更新时间 trigger
	_, err = r.db.Exec(`
		CREATE OR REPLACE FUNCTION update_orders_timestamp()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = CURRENT_TIMESTAMP;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql
	`)
	if err != nil {
		return fmt.Errorf("failed to create trigger function: %w", err)
	}

	_, err = r.db.Exec(`
		DROP TRIGGER IF EXISTS orders_updated ON orders
	`)
	if err != nil {
		return fmt.Errorf("failed to drop trigger: %w", err)
	}

	_, err = r.db.Exec(`
		CREATE TRIGGER orders_updated
		BEFORE UPDATE ON orders
		FOR EACH ROW
		EXECUTE FUNCTION update_orders_timestamp()
	`)
	if err != nil {
		return fmt.Errorf("failed to create trigger: %w", err)
	}

	return nil
}

// GenerateOrderNo 生成订单号
func (r *OrderRepository) GenerateOrderNo() string {
	now := time.Now()
	dateStr := now.Format("20060102")
	
	// 获取当天的订单数量
	countSQL := "SELECT COUNT(*) FROM orders WHERE created_at::date = CURRENT_DATE"
	var count int
	r.db.QueryRow(countSQL).Scan(&count)
	
	return fmt.Sprintf("%s%07d", dateStr, count+1)
}

// GeneratePickupCode 生成取货码
func (r *OrderRepository) GeneratePickupCode() string {
	return uuid.New().String()[:8]
}

// Create 创建订单 (带事务)
func (r *OrderRepository) Create(req *model.CreateOrderRequest, userID string, items []model.OrderItem) (*model.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	orderNo := r.GenerateOrderNo()
	pickupCode := r.GeneratePickupCode()

	customerInfoJSON, err := json.Marshal(req.CustomerInfo)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal customer info: %w", err)
	}

	var totalAmount, originalAmount float64
	for _, item := range items {
		totalAmount += item.TotalPrice
		originalAmount += item.UnitPrice * float64(item.Quantity)
	}
	discountAmount := originalAmount - totalAmount

	var paymentExpiresAt *time.Time
	// 在线支付方式需要设置支付过期时间（10分钟）
	onlineMethods := map[model.PaymentMethod]bool{
		model.PaymentMethodPayPal: true,
	}
	if onlineMethods[req.PaymentMethod] {
		expires := time.Now().Add(10 * time.Minute)
		paymentExpiresAt = &expires
	}

	var orderID int64
	err = tx.QueryRow(`
		INSERT INTO orders (
			order_no, user_id, status, payment_method, total_amount, 
			original_amount, discount_amount, customer_info, pickup_code,
			payment_expires_at, note
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`,
		orderNo, userID, model.OrderStatusPending, req.PaymentMethod,
		totalAmount, originalAmount, discountAmount, customerInfoJSON,
		pickupCode, paymentExpiresAt, req.Note,
	).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}

	for i := range items {
		items[i].OrderID = orderID

		// Marshal maps to JSON for PostgreSQL JSONB columns
		productNameJSON, _ := json.Marshal(items[i].ProductName)
		var productDescJSON []byte
		if items[i].ProductDesc != nil {
			productDescJSON, _ = json.Marshal(items[i].ProductDesc)
		}

		_, err = tx.Exec(`
			INSERT INTO order_items (
				order_id, product_id, product_name, product_description,
				image_url, quantity, unit_price, total_price
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`,
			orderID, items[i].ProductID, string(productNameJSON),
			string(productDescJSON), items[i].ImageURL,
			items[i].Quantity, items[i].UnitPrice, items[i].TotalPrice,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to insert order item: %w", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	nowTime := time.Now()
	order := &model.Order{
		ID:               orderID,
		OrderNo:          orderNo,
		UserID:           userID,
		Status:           model.OrderStatusPending,
		PaymentMethod:    req.PaymentMethod,
		TotalAmount:      totalAmount,
		OriginalAmount:   originalAmount,
		DiscountAmount:   discountAmount,
		CustomerInfo:     req.CustomerInfo,
		PickupCode:       &pickupCode,
		PaymentExpiresAt: paymentExpiresAt,
		Note:             req.Note,
		CreatedAt:        nowTime,
		UpdatedAt:        nowTime,
		Items:            items,
	}

	return order, nil
}

// CreateWithStockDeduct 创建订单并扣减库存（用于秒杀场景）
func (r *OrderRepository) CreateWithStockDeduct(userID string, req *model.CreateOrderRequest, items []model.OrderItem) (*model.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// 锁定并检查库存
	for _, item := range items {
		var currentStock int
		err = tx.QueryRow(`
			SELECT stock FROM products WHERE id = $1 AND is_active = TRUE
			FOR UPDATE
		`, item.ProductID).Scan(&currentStock)
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product not found: %d", item.ProductID)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to check stock: %w", err)
		}

		if currentStock < item.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %d: %d/%d", item.ProductID, currentStock, item.Quantity)
		}
	}

	// 扣减库存
	for _, item := range items {
		result, err := tx.Exec(`
			UPDATE products SET stock = stock - $1 
			WHERE id = $2 AND stock >= $1
		`, item.Quantity, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to deduct stock for product %d: %w", item.ProductID, err)
		}

		affected, _ := result.RowsAffected()
		if affected == 0 {
			return nil, fmt.Errorf("stock validation failed for product %d", item.ProductID)
		}
	}

	orderNo := r.GenerateOrderNo()
	pickupCode := r.GeneratePickupCode()

	customerInfoJSON, err := json.Marshal(req.CustomerInfo)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal customer info: %w", err)
	}

	var totalAmount, originalAmount float64
	for _, item := range items {
		totalAmount += item.TotalPrice
		originalAmount += item.UnitPrice * float64(item.Quantity)
	}
	discountAmount := originalAmount - totalAmount

	var paymentExpiresAt *time.Time
	onlineMethods := map[model.PaymentMethod]bool{
		model.PaymentMethodPayPal: true,
	}
	if onlineMethods[req.PaymentMethod] {
		expires := time.Now().Add(10 * time.Minute)
		paymentExpiresAt = &expires
	}

	var orderID int64
	err = tx.QueryRow(`
		INSERT INTO orders (
			order_no, user_id, status, payment_method, total_amount, 
			original_amount, discount_amount, customer_info, pickup_code,
			payment_expires_at, note
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`,
		orderNo, userID, model.OrderStatusPending, req.PaymentMethod,
		totalAmount, originalAmount, discountAmount, customerInfoJSON,
		pickupCode, paymentExpiresAt, req.Note,
	).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}

	for i := range items {
		items[i].OrderID = orderID

		productNameJSON, _ := json.Marshal(items[i].ProductName)
		var productDescJSON []byte
		if items[i].ProductDesc != nil {
			productDescJSON, _ = json.Marshal(items[i].ProductDesc)
		}

		_, err = tx.Exec(`
			INSERT INTO order_items (
				order_id, product_id, product_name, product_description,
				image_url, quantity, unit_price, total_price
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`,
			orderID, items[i].ProductID, string(productNameJSON),
			string(productDescJSON), items[i].ImageURL,
			items[i].Quantity, items[i].UnitPrice, items[i].TotalPrice,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to insert order item: %w", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	nowTime := time.Now()
	order := &model.Order{
		ID:               orderID,
		OrderNo:          orderNo,
		UserID:           userID,
		Status:           model.OrderStatusPending,
		PaymentMethod:    req.PaymentMethod,
		TotalAmount:      totalAmount,
		OriginalAmount:   originalAmount,
		DiscountAmount:   discountAmount,
		CustomerInfo:     req.CustomerInfo,
		PickupCode:       &pickupCode,
		PaymentExpiresAt: paymentExpiresAt,
		Note:             req.Note,
		CreatedAt:        nowTime,
		UpdatedAt:        nowTime,
		Items:            items,
	}

	return order, nil
}

// CreateGroupBuyOrder 创建拼团订单
func (r *OrderRepository) CreateGroupBuyOrder(userID string, productID int, price float64, cartItems []model.CartItem, paymentMethod model.PaymentMethod) (*model.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	orderNo := r.GenerateOrderNo()
	pickupCode := r.GenerateOrderNo()[:8]

	customerInfo := model.CustomerInfo{
		Name:  "Group Buy Customer",
		Phone: "",
	}
	customerInfoJSON, _ := json.Marshal(customerInfo)

	// 准备 note 指针
	noteStr := "Group buy order"
	notePtr := &noteStr

	var totalAmount float64
	items := make([]model.OrderItem, 0, len(cartItems))

	for _, cartItem := range cartItems {
		itemTotal := cartItem.Price * float64(cartItem.Quantity)
		totalAmount += itemTotal

		item := model.OrderItem{
			OrderID:      0,
			ProductID:    cartItem.ProductID,
			ProductName:  map[string]string{"zh": cartItem.Name},
			ProductDesc:  nil,
			ImageURL:     "",
			Quantity:     cartItem.Quantity,
			UnitPrice:    cartItem.Price,
			TotalPrice:   itemTotal,
			CreatedAt:    time.Now(),
		}
		items = append(items, item)
	}

	// 设置支付过期时间（仅在线支付需要）
	var paymentExpiresAt *time.Time
	onlineMethods := map[model.PaymentMethod]bool{
		model.PaymentMethodPayPal: true,
	}
	if onlineMethods[paymentMethod] {
		expires := time.Now().Add(10 * time.Minute)
		paymentExpiresAt = &expires
	}

	var orderID int64
	err = tx.QueryRow(`
		INSERT INTO orders (
			order_no, user_id, status, payment_method, total_amount, 
			original_amount, discount_amount, customer_info, pickup_code, note,
			payment_expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`,
		orderNo, userID, model.OrderStatusPending, paymentMethod,
		totalAmount, totalAmount, 0, customerInfoJSON,
		pickupCode, noteStr, paymentExpiresAt,
	).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}

	for i := range items {
		items[i].OrderID = orderID

		// Marshal maps to JSON for PostgreSQL JSONB columns
		productNameJSON, _ := json.Marshal(items[i].ProductName)
		var productDescJSON []byte
		if items[i].ProductDesc != nil {
			productDescJSON, _ = json.Marshal(items[i].ProductDesc)
		}

		_, err = tx.Exec(`
			INSERT INTO order_items (
				order_id, product_id, product_name, product_description,
				image_url, quantity, unit_price, total_price
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`,
			orderID, items[i].ProductID, string(productNameJSON),
			string(productDescJSON), items[i].ImageURL,
			items[i].Quantity, items[i].UnitPrice, items[i].TotalPrice,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to insert order item: %w", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	nowTime := time.Now()
	order := &model.Order{
		ID:          orderID,
		OrderNo:     orderNo,
		UserID:      userID,
		Status:      model.OrderStatusPending,
		PaymentMethod: paymentMethod,
		TotalAmount: totalAmount,
		OriginalAmount: totalAmount,
		DiscountAmount: 0,
		CustomerInfo: customerInfo,
		PickupCode:  &pickupCode,
		Note:        notePtr,
		CreatedAt:   nowTime,
		UpdatedAt:   nowTime,
		Items:       items,
	}

	return order, nil
}

// UpdateGroupBuyID 更新订单的拼团ID
func (r *OrderRepository) UpdateGroupBuyID(orderID, groupBuyID int64) error {
	_, err := r.db.Exec(
		"UPDATE orders SET group_buy_id = $1 WHERE id = $2",
		groupBuyID, orderID,
	)
	return err
}

// GetByID 根据ID获取订单
func (r *OrderRepository) GetByID(orderID int64, userID string) (*model.Order, error) {
	var order model.Order
	var customerInfoJSON []byte
	var groupBuyID sql.NullInt64

	err := r.db.QueryRow(`
		SELECT id, order_no, user_id, status, payment_method, total_amount,
			original_amount, discount_amount, payment_intent_id, stripe_charge_id,
			paypal_order_id, transaction_id, customer_info, pickup_code,
			estimated_ready, picked_up_at, payment_expires_at, note,
			COALESCE(group_buy_id, 0), created_at, updated_at, paid_at, completed_at
		FROM orders WHERE id = $1 AND user_id = $2
	`, orderID, userID).Scan(
		&order.ID, &order.OrderNo, &order.UserID, &order.Status, &order.PaymentMethod,
		&order.TotalAmount, &order.OriginalAmount, &order.DiscountAmount,
		&order.PaymentIntentID, &order.StripeChargeID, &order.PayPalOrderID,
		&order.TransactionID, &customerInfoJSON, &order.PickupCode,
		&order.EstimatedReady, &order.PickedUpAt, &order.PaymentExpiresAt,
		&order.Note, &groupBuyID, &order.CreatedAt, &order.UpdatedAt, &order.PaidAt, &order.CompletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	// 转换 groupBuyID
	if groupBuyID.Valid {
		order.GroupBuyID = &groupBuyID.Int64
	}

	if err := json.Unmarshal(customerInfoJSON, &order.CustomerInfo); err != nil {
		return nil, fmt.Errorf("failed to unmarshal customer info: %w", err)
	}

	items, err := r.GetItems(orderID)
	if err != nil {
		return nil, err
	}
	order.Items = items

	return &order, nil
}

// GetByOrderNo 根据订单号获取订单
func (r *OrderRepository) GetByOrderNo(orderNo string) (*model.Order, error) {
	var order model.Order
	var customerInfoJSON []byte
	var groupBuyID sql.NullInt64

	err := r.db.QueryRow(`
		SELECT id, order_no, user_id, status, payment_method, total_amount,
			original_amount, discount_amount, payment_intent_id, stripe_charge_id,
			paypal_order_id, transaction_id, customer_info, pickup_code,
			estimated_ready, picked_up_at, payment_expires_at, note,
			COALESCE(group_buy_id, 0), created_at, updated_at, paid_at, completed_at
		FROM orders WHERE order_no = $1
	`, orderNo).Scan(
		&order.ID, &order.OrderNo, &order.UserID, &order.Status, &order.PaymentMethod,
		&order.TotalAmount, &order.OriginalAmount, &order.DiscountAmount,
		&order.PaymentIntentID, &order.StripeChargeID, &order.PayPalOrderID,
		&order.TransactionID, &customerInfoJSON, &order.PickupCode,
		&order.EstimatedReady, &order.PickedUpAt, &order.PaymentExpiresAt,
		&order.Note, &groupBuyID, &order.CreatedAt, &order.UpdatedAt, &order.PaidAt, &order.CompletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	// 转换 groupBuyID
	if groupBuyID.Valid {
		order.GroupBuyID = &groupBuyID.Int64
	}

	if err := json.Unmarshal(customerInfoJSON, &order.CustomerInfo); err != nil {
		return nil, fmt.Errorf("failed to unmarshal customer info: %w", err)
	}

	return &order, nil
}

// GetItems 获取订单项
func (r *OrderRepository) GetItems(orderID int64) ([]model.OrderItem, error) {
	rows, err := r.db.Query(`
		SELECT id, order_id, product_id, product_name, product_description,
			image_url, quantity, unit_price, total_price, created_at
		FROM order_items WHERE order_id = $1
	`, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}
	defer rows.Close()

	var items []model.OrderItem
	for rows.Next() {
		var item model.OrderItem
		var productNameJSON, productDescJSON []byte

		err := rows.Scan(
			&item.ID, &item.OrderID, &item.ProductID, &productNameJSON,
			&productDescJSON, &item.ImageURL, &item.Quantity,
			&item.UnitPrice, &item.TotalPrice, &item.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}

		if err := json.Unmarshal(productNameJSON, &item.ProductName); err != nil {
			return nil, fmt.Errorf("failed to unmarshal product name: %w", err)
		}
		if productDescJSON != nil {
			if err := json.Unmarshal(productDescJSON, &item.ProductDesc); err != nil {
				return nil, fmt.Errorf("failed to unmarshal product desc: %w", err)
			}
		}

		items = append(items, item)
	}

	return items, nil
}

// ListByUser 获取用户订单列表
func (r *OrderRepository) ListByUser(userID string, page, pageSize int) ([]model.OrderListItem, int, error) {
	var total int
	countSQL := "SELECT COUNT(*) FROM orders WHERE user_id = $1"
	if err := r.db.QueryRow(countSQL, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	offset := (page - 1) * pageSize
	rows, err := r.db.Query(`
		SELECT id, order_no, status, payment_method, total_amount, created_at, paid_at
		FROM orders WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []model.OrderListItem
	for rows.Next() {
		var order model.OrderListItem
		err := rows.Scan(
			&order.OrderID, &order.OrderNo, &order.Status,
			&order.PaymentMethod, &order.TotalAmount, &order.CreatedAt, &order.PaidAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, order)
	}

	return orders, total, nil
}

// UpdateStatus 更新订单状态
func (r *OrderRepository) UpdateStatus(orderID int64, status model.OrderStatus) error {
	var sql string
	var arg interface{}

	switch status {
	case model.OrderStatusPaid:
		sql = "UPDATE orders SET status = $1, paid_at = CURRENT_TIMESTAMP WHERE id = $2"
		arg = status
	case model.OrderStatusProcessing, model.OrderStatusCancelled, model.OrderStatusCancelledTimeout:
		sql = "UPDATE orders SET status = $1 WHERE id = $2"
		arg = status
	default:
		sql = "UPDATE orders SET status = $1 WHERE id = $2"
		arg = status
	}

	_, err := r.db.Exec(sql, arg, orderID)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}
	return nil
}

// ConfirmOrder 确认订单完成（顾客取货或确认送达）
func (r *OrderRepository) ConfirmOrder(orderID int64, completedAt *time.Time) error {
	_, err := r.db.Exec(`
		UPDATE orders
		SET status = $1, completed_at = $2, picked_up_at = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3
	`,
		model.OrderStatusCompleted,
		completedAt,
		orderID,
	)
	if err != nil {
		return fmt.Errorf("failed to confirm order: %w", err)
	}
	return nil
}

// UpdatePaymentIntent 更新支付意图ID
func (r *OrderRepository) UpdatePaymentIntent(orderID int64, paymentIntentID string) error {
	_, err := r.db.Exec(
		"UPDATE orders SET payment_intent_id = $1 WHERE id = $2",
		paymentIntentID, orderID,
	)
	if err != nil {
		return fmt.Errorf("failed to update payment intent: %w", err)
	}
	return nil
}

// UpdateOrder 更新订单信息
func (r *OrderRepository) UpdateOrder(order *model.Order) error {
	_, err := r.db.Exec(`
		UPDATE orders SET 
			status = $1,
			payment_intent_id = $2,
			paypal_order_id = $3,
			transaction_id = $4,
			paid_at = $5,
			completed_at = $6,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
	`,
		order.Status,
		order.PaymentIntentID,
		order.PayPalOrderID,
		order.TransactionID,
		order.PaidAt,
		order.CompletedAt,
		order.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update order: %w", err)
	}
	return nil
}

// UpdatePayPalOrderID 更新 PayPal 订单ID
func (r *OrderRepository) UpdatePayPalOrderID(orderID int64, payPalOrderID string) error {
	_, err := r.db.Exec(
		"UPDATE orders SET paypal_order_id = $1 WHERE id = $2",
		payPalOrderID, orderID,
	)
	if err != nil {
		return fmt.Errorf("failed to update PayPal order ID: %w", err)
	}
	return nil
}

// UpdateTransactionID 更新交易ID（用于微信、支付宝等）
func (r *OrderRepository) UpdateTransactionID(orderID int64, transactionID string) error {
	_, err := r.db.Exec(
		"UPDATE orders SET transaction_id = $1 WHERE id = $2",
		transactionID, orderID,
	)
	if err != nil {
		return fmt.Errorf("failed to update transaction ID: %w", err)
	}
	return nil
}

// GetByTransactionID 根据交易ID获取订单
func (r *OrderRepository) GetByTransactionID(transactionID string) (*model.Order, error) {
	var order model.Order
	var customerInfoJSON []byte
	var groupBuyID sql.NullInt64

	err := r.db.QueryRow(`
		SELECT id, order_no, user_id, status, payment_method, total_amount,
			original_amount, discount_amount, payment_intent_id, stripe_charge_id,
			paypal_order_id, transaction_id, customer_info, pickup_code,
			estimated_ready, picked_up_at, payment_expires_at, note,
			COALESCE(group_buy_id, 0), created_at, updated_at, paid_at, completed_at
		FROM orders WHERE transaction_id = $1
	`, transactionID).Scan(
		&order.ID, &order.OrderNo, &order.UserID, &order.Status, &order.PaymentMethod,
		&order.TotalAmount, &order.OriginalAmount, &order.DiscountAmount,
		&order.PaymentIntentID, &order.StripeChargeID, &order.PayPalOrderID,
		&order.TransactionID, &customerInfoJSON, &order.PickupCode,
		&order.EstimatedReady, &order.PickedUpAt, &order.PaymentExpiresAt,
		&order.Note, &groupBuyID, &order.CreatedAt, &order.UpdatedAt, &order.PaidAt, &order.CompletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if groupBuyID.Valid {
		order.GroupBuyID = &groupBuyID.Int64
	}

	json.Unmarshal(customerInfoJSON, &order.CustomerInfo)
	order.Items, _ = r.GetItems(order.ID)

	return &order, nil
}

// CancelExpiredOrders 取消过期订单
func (r *OrderRepository) CancelExpiredOrders() (int64, error) {
	result, err := r.db.Exec(`
		UPDATE orders 
		SET status = 'CANCELLED_TIMEOUT'
		WHERE status = 'PENDING' 
		AND payment_expires_at IS NOT NULL 
		AND payment_expires_at < CURRENT_TIMESTAMP
	`)
	if err != nil {
		return 0, fmt.Errorf("failed to cancel expired orders: %w", err)
	}
	return result.RowsAffected()
}

// ListAdmin 管理员订单列表
func (r *OrderRepository) ListAdmin(page, pageSize int, status, startDate, endDate string) ([]model.OrderListItem, int, error) {
	// 构建查询条件
	whereClause := "1=1"
	args := []interface{}{}
	argIdx := 1

	if status != "" {
		whereClause += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}
	if startDate != "" {
		whereClause += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, startDate)
		argIdx++
	}
	if endDate != "" {
		whereClause += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, endDate)
		argIdx++
	}

	// 获取总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders WHERE %s", whereClause)
	var total int
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// 获取列表
	args = append(args, pageSize, (page-1)*pageSize)
	query := fmt.Sprintf(`
		SELECT id, order_no, user_id, status, payment_method, total_amount, 
			original_amount, discount_amount, customer_info, pickup_code,
			created_at, updated_at, paid_at, completed_at
		FROM orders WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []model.OrderListItem
	for rows.Next() {
		var order model.OrderListItem
		var customerInfoJSON []byte

		err := rows.Scan(
			&order.OrderID, &order.OrderNo, &order.UserID, &order.Status,
			&order.PaymentMethod, &order.TotalAmount, &order.OriginalAmount,
			&order.DiscountAmount, &customerInfoJSON, &order.PickupCode,
			&order.CreatedAt, &order.UpdatedAt, &order.PaidAt, &order.CompletedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		json.Unmarshal(customerInfoJSON, &order.CustomerInfo)
		orders = append(orders, order)
	}

	return orders, total, nil
}

// GetByIDAdmin 管理员获取订单详情
func (r *OrderRepository) GetByIDAdmin(orderID int64) (*model.Order, error) {
	var order model.Order
	var customerInfoJSON []byte
	var groupBuyID sql.NullInt64

	err := r.db.QueryRow(`
		SELECT id, order_no, user_id, status, payment_method, total_amount,
			original_amount, discount_amount, payment_intent_id, stripe_charge_id,
			paypal_order_id, transaction_id, customer_info, pickup_code,
			estimated_ready, picked_up_at, payment_expires_at, note,
			COALESCE(group_buy_id, 0), created_at, updated_at, paid_at, completed_at
		FROM orders WHERE id = $1
	`, orderID).Scan(
		&order.ID, &order.OrderNo, &order.UserID, &order.Status, &order.PaymentMethod,
		&order.TotalAmount, &order.OriginalAmount, &order.DiscountAmount,
		&order.PaymentIntentID, &order.StripeChargeID, &order.PayPalOrderID,
		&order.TransactionID, &customerInfoJSON, &order.PickupCode,
		&order.EstimatedReady, &order.PickedUpAt, &order.PaymentExpiresAt,
		&order.Note, &groupBuyID, &order.CreatedAt, &order.UpdatedAt, &order.PaidAt, &order.CompletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// 转换 groupBuyID
	if groupBuyID.Valid {
		order.GroupBuyID = &groupBuyID.Int64
	}

	json.Unmarshal(customerInfoJSON, &order.CustomerInfo)
	order.Items, _ = r.GetItems(orderID)

	return &order, nil
}

// GetStatsByDate 按日期获取统计
func (r *OrderRepository) GetStatsByDate(startDate, endDate string) (int, float64, error) {
	var count int
	var revenue float64

	countQuery := "SELECT COUNT(*) FROM orders WHERE status IN ('PAID', 'PROCESSING', 'READY', 'COMPLETED') AND created_at >= $1 AND created_at <= $2"
	if err := r.db.QueryRow(countQuery, startDate, endDate).Scan(&count); err != nil {
		return 0, 0, err
	}

	revenueQuery := "SELECT COALESCE(SUM(total_amount), 0) FROM orders WHERE status IN ('PAID', 'PROCESSING', 'READY', 'COMPLETED') AND created_at >= $1 AND created_at <= $2"
	if err := r.db.QueryRow(revenueQuery, startDate, endDate).Scan(&revenue); err != nil {
		return 0, 0, err
	}

	return count, revenue, nil
}

// GetAllStats 获取全部统计
func (r *OrderRepository) GetAllStats() (int, float64, error) {
	var count int
	var revenue float64

	if err := r.db.QueryRow("SELECT COUNT(*) FROM orders WHERE status IN ('PAID', 'PROCESSING', 'READY', 'COMPLETED')").Scan(&count); err != nil {
		return 0, 0, err
	}

	if err := r.db.QueryRow("SELECT COALESCE(SUM(total_amount), 0) FROM orders WHERE status IN ('PAID', 'PROCESSING', 'READY', 'COMPLETED')").Scan(&revenue); err != nil {
		return 0, 0, err
	}

	return count, revenue, nil
}

// GetByIDSimple 获取订单（简化版，不包含 items）
func (r *OrderRepository) GetByIDSimple(orderID int64) (*model.Order, error) {
	var order model.Order
	var customerInfoJSON []byte
	var groupBuyID sql.NullInt64

	err := r.db.QueryRow(`
		SELECT id, order_no, user_id, status, payment_method, total_amount
		FROM orders WHERE id = $1
	`, orderID).Scan(
		&order.ID, &order.OrderNo, &order.UserID, &order.Status,
		&order.PaymentMethod, &order.TotalAmount,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if groupBuyID.Valid {
		order.GroupBuyID = &groupBuyID.Int64
	}

	json.Unmarshal(customerInfoJSON, &order.CustomerInfo)
	return &order, nil
}

// CountToday 统计今天的订单数
func (r *OrderRepository) CountToday(date string) (int, error) {
	var count int
	query := "SELECT COUNT(*) FROM orders WHERE created_at::date = $1"
	if err := r.db.QueryRow(query, date).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// CountByStatus 按状态统计订单数
func (r *OrderRepository) CountByStatus(status model.OrderStatus) (int, error) {
	var count int
	query := "SELECT COUNT(*) FROM orders WHERE status = $1"
	if err := r.db.QueryRow(query, status).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// GetTodayRevenue 获取今日收入
func (r *OrderRepository) GetTodayRevenue(date string) (float64, error) {
	var revenue float64
	query := "SELECT COALESCE(SUM(total_amount), 0) FROM orders WHERE status IN ('PAID', 'COMPLETED') AND created_at::date = $1"
	if err := r.db.QueryRow(query, date).Scan(&revenue); err != nil {
		return 0, err
	}
	return revenue, nil
}

// ListAll 获取所有订单（管理员）
func (r *OrderRepository) ListAll(page, pageSize int, status string) ([]model.OrderListItem, int, error) {
	whereClause := "1=1"
	args := []interface{}{}
	argIdx := 1

	if status != "" {
		whereClause += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	// 获取总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders WHERE %s", whereClause)
	var total int
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// 获取列表
	args = append(args, pageSize, (page-1)*pageSize)
	query := fmt.Sprintf(`
		SELECT id, order_no, user_id, status, payment_method, total_amount, 
			original_amount, discount_amount, customer_info, pickup_code,
			created_at, updated_at, paid_at, completed_at
		FROM orders WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []model.OrderListItem
	for rows.Next() {
		var order model.OrderListItem
		var customerInfoJSON []byte

		err := rows.Scan(
			&order.OrderID, &order.OrderNo, &order.UserID, &order.Status,
			&order.PaymentMethod, &order.TotalAmount, &order.OriginalAmount,
			&order.DiscountAmount, &customerInfoJSON, &order.PickupCode,
			&order.CreatedAt, &order.UpdatedAt, &order.PaidAt, &order.CompletedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		json.Unmarshal(customerInfoJSON, &order.CustomerInfo)
		orders = append(orders, order)
	}

	return orders, total, nil
}
