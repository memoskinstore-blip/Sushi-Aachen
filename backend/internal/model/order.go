package model

import (
	"encoding/json"
	"time"
)

// OrderStatus 订单状态
type OrderStatus string

const (
	OrderStatusPending          OrderStatus = "PENDING"           // 待支付
	OrderStatusProcessing       OrderStatus = "PROCESSING"        // 处理中
	OrderStatusPaid             OrderStatus = "PAID"              // 已支付
	OrderStatusCompleted        OrderStatus = "COMPLETED"         // 已完成
	OrderStatusCancelled        OrderStatus = "CANCELLED"         // 已取消
	OrderStatusCancelledTimeout OrderStatus = "CANCELLED_TIMEOUT" // 超时取消
	OrderStatusRefunded         OrderStatus = "REFUNDED"         // 已退款
)

// PaymentMethod 支付方式
type PaymentMethod string

const (
	PaymentMethodPayPal  PaymentMethod = "paypal"   // PayPal在线支付
	PaymentMethodCash    PaymentMethod = "cash"     // 现金支付（门店取货）
	PaymentMethodWeChat  PaymentMethod = "wechat"   // 微信支付（到店扫码）
	PaymentMethodAlipay  PaymentMethod = "alipay"   // 支付宝支付（到店扫码）
)

// CustomerInfo 客户信息
type CustomerInfo struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

// Order 订单模型
type Order struct {
	ID               int64          `json:"id"`
	OrderNo          string         `json:"order_no"`
	UserID           string         `json:"user_id"`
	Status           OrderStatus    `json:"status"`
	PaymentMethod    PaymentMethod  `json:"payment_method"`
	TotalAmount      float64        `json:"total_amount"`
	OriginalAmount   float64        `json:"original_amount"`
	DiscountAmount   float64        `json:"discount_amount"`

	// Payment IDs
	PaymentIntentID  *string        `json:"payment_intent_id,omitempty"`
	StripeChargeID   *string        `json:"stripe_charge_id,omitempty"`
	PayPalOrderID    *string        `json:"paypal_order_id,omitempty"`
	TransactionID    *string        `json:"transaction_id,omitempty"`

	// Customer Info
	CustomerInfo     CustomerInfo   `json:"customer_info"`

	// Pickup Info
	PickupCode       *string        `json:"pickup_code,omitempty"`
	EstimatedReady   *time.Time     `json:"estimated_ready,omitempty"`
	PickedUpAt       *time.Time     `json:"picked_up_at,omitempty"`

	// Payment Expiration
	PaymentExpiresAt *time.Time     `json:"payment_expires_at,omitempty"`

	Note             *string        `json:"note,omitempty"`

	// Group Buy
	GroupBuyID       *int64         `json:"group_buy_id,omitempty"`

	// Timestamps
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	PaidAt           *time.Time     `json:"paid_at,omitempty"`
	CompletedAt      *time.Time     `json:"completed_at,omitempty"`

	// Items (not stored in DB, for API response)
	Items            []OrderItem    `json:"items,omitempty"`
}

// OrderItem 订单项模型
type OrderItem struct {
	ID             int64             `json:"id"`
	OrderID        int64             `json:"order_id"`
	ProductID      int               `json:"product_id"`
	ProductName    map[string]string `json:"product_name"`
	ProductDesc    map[string]string `json:"product_description,omitempty"`
	ImageURL       string            `json:"image_url,omitempty"`
	Quantity       int               `json:"quantity"`
	UnitPrice      float64           `json:"unit_price"`
	TotalPrice     float64           `json:"total_price"`
	CreatedAt      time.Time         `json:"created_at"`
}

// OrderItemInput 订单项输入
type OrderItemInput struct {
	ProductID int     `json:"product_id" binding:"required"`
	Quantity  int     `json:"quantity" binding:"required,min=1"`
}

// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
	CartItems      []OrderItemInput `json:"cart_items" binding:"required,min=1,dive"`
	PaymentMethod  PaymentMethod    `json:"payment_method" binding:"required"`
	CustomerInfo   CustomerInfo     `json:"customer_info" binding:"required"`
	Note           *string          `json:"note,omitempty"`
	IdempotencyKey *string          `json:"idempotency_key,omitempty"`
}

// OrderResponse 订单响应
type OrderResponse struct {
	OrderID   int64           `json:"order_id"`
	OrderNo   string          `json:"order_no"`
	Status    OrderStatus     `json:"status"`
	Payment   PaymentResponse `json:"payment"`
	TotalAmount float64       `json:"total_amount"`
	ItemCount int             `json:"item_count"`
	CreatedAt time.Time       `json:"created_at"`
}

// PaymentResponse 支付响应
type PaymentResponse struct {
	Method        PaymentMethod `json:"method"`
	Status        string        `json:"status"`
	ExpiresAt     *time.Time    `json:"expires_at,omitempty"`
	InitializeData interface{}  `json:"initialize_data,omitempty"`
}

// InitializePaymentRequest 初始化支付请求
type InitializePaymentRequest struct {
	OrderID int64 `json:"order_id" binding:"required"`
}

// InitializePaymentResponse 初始化支付响应
type InitializePaymentResponse struct {
	ClientSecret   string             `json:"client_secret,omitempty"`
	PaymentIntentID string            `json:"payment_intent_id,omitempty"`
	ApprovalURL    string             `json:"approval_url,omitempty"`
	PayPalOrderID  string             `json:"paypal_order_id,omitempty"`
	ExpiresAt      *time.Time         `json:"expires_at,omitempty"`
	PickupInfo     *PickupInfo        `json:"pickup_info,omitempty"`
}

// PickupInfo 取货信息
type PickupInfo struct {
	StoreAddress     string `json:"store_address"`
	StoreName        string `json:"store_name"`
	PickupCode       string `json:"pickup_code"`
	PickupHours      string `json:"pickup_hours"`
	EstimatedReady   string `json:"estimated_ready_time"`
}

// OrderListResponse 订单列表响应
type OrderListResponse struct {
	Orders     []OrderListItem `json:"orders"`
	Pagination Pagination      `json:"pagination"`
}

// OrderListItem 订单列表项
type OrderListItem struct {
	OrderID      int64        `json:"order_id"`
	OrderNo      string       `json:"order_no"`
	UserID       string       `json:"user_id"`
	Status       OrderStatus  `json:"status"`
	PaymentMethod PaymentMethod `json:"payment_method"`
	TotalAmount  float64      `json:"total_amount"`
	OriginalAmount float64    `json:"original_amount"`
	DiscountAmount float64    `json:"discount_amount"`
	CustomerInfo CustomerInfo `json:"customer_info"`
	PickupCode   *string      `json:"pickup_code,omitempty"`
	ItemCount    int          `json:"item_count"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	PaidAt       *time.Time   `json:"paid_at,omitempty"`
	CompletedAt  *time.Time   `json:"completed_at,omitempty"`
}

// Pagination 分页信息
type Pagination struct {
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalPages int `json:"total_pages"`
}

// CustomerInfoJSON 用于数据库存储
type CustomerInfoJSON struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

// ToJSON 转换为 JSON 字符串
func (c *CustomerInfo) ToJSON() ([]byte, error) {
	return json.Marshal(c)
}

// FromJSON 从 JSON 字符串解析
func (c *CustomerInfo) FromJSON(data []byte) error {
	return json.Unmarshal(data, c)
}

// OrderItemJSON 用于数据库存储
type OrderItemJSON struct {
	ProductID      int               `json:"product_id"`
	ProductName    map[string]string `json:"product_name"`
	ProductDesc    map[string]string `json:"product_description,omitempty"`
	ImageURL       string            `json:"image_url,omitempty"`
	Quantity       int               `json:"quantity"`
	UnitPrice      float64           `json:"unit_price"`
	TotalPrice     float64           `json:"total_price"`
}
