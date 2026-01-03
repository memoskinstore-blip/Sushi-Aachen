package model

import "time"

// User 用户模型
type User struct {
	ID                string    `json:"id"`
	Email             string    `json:"email"`
	Name              string    `json:"name"`
	Password          string    `json:"-"` // 不返回密码
	Phone             string    `json:"phone,omitempty"`
	PreferredLanguage string    `json:"preferred_language"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required,min=2,max=50"`
	Phone    string `json:"phone,omitempty"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse 认证响应
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// Product 商品模型（扩展版）
type Product struct {
	ID              int               `json:"id"`
	Name            map[string]string `json:"name"`
	Description     map[string]string `json:"description"`
	OriginalPrice   float64           `json:"original_price"`
	SeckillPrice    *float64          `json:"seckill_price,omitempty"`
	StockStatus     string            `json:"stock_status"`  // available, coming_soon, sold_out
	ActivityType    string            `json:"activity_type"` // none, seckill, group_buy
	ActivityEndTime *time.Time        `json:"activity_end_time,omitempty"`
	Stock           int               `json:"stock"`
	Images          []string          `json:"images"`
}

// CartItem 购物车项
type CartItem struct {
	ProductID int     `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"` // 下单时的价格
	Name      string  `json:"name"`  // 产品名称（当前语言）
}

// Cart 购物车
type Cart struct {
	UserID string     `json:"user_id"`
	Items  []CartItem `json:"items"`
}
