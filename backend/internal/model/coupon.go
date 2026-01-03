package model

import "time"

// CouponType 优惠券类型
type CouponType string

const (
	CouponTypePercentage CouponType = "PERCENTAGE" // 百分比折扣
	CouponTypeFixed      CouponType = "FIXED"      // 固定金额
)

// Coupon 优惠券模型
type Coupon struct {
	ID            int64       `json:"id"`
	Code          string      `json:"code"`
	Type          CouponType  `json:"type"`
	Value         float64     `json:"value"`          // 折扣值 (百分比或金额)
	MinOrderAmount float64    `json:"min_order_amount"` // 最低订单金额
	MaxDiscount   *float64    `json:"max_discount,omitempty"` // 最大折扣金额（百分比类型时）
	ValidFrom     time.Time   `json:"valid_from"`
	ValidUntil    time.Time   `json:"valid_until"`
	MaxUsage      int         `json:"max_usage"`          // 最大使用次数
	CurrentUsage  int         `json:"current_usage"`      // 已使用次数
	IsActive      bool        `json:"is_active"`
	CreatedAt     time.Time   `json:"created_at"`
	CreatedBy     string      `json:"created_by"`
}

// CouponUsage 优惠券使用记录
type CouponUsage struct {
	ID        int64     `json:"id"`
	CouponID  int64     `json:"coupon_id"`
	UserID    string    `json:"user_id"`
	OrderID   int64     `json:"order_id"`
	UsedAt    time.Time `json:"used_at"`
}

// CreateCouponRequest 创建优惠券请求
type CreateCouponRequest struct {
	Code          string     `json:"code" binding:"required,min=4,max=20"`
	Type          CouponType `json:"type" binding:"required,oneof=PERCENTAGE FIXED"`
	Value         float64    `json:"value" binding:"required,gt=0"`
	MinOrderAmount float64   `json:"min_order_amount"`
	MaxDiscount   *float64   `json:"max_discount"`
	ValidFrom     time.Time  `json:"valid_from" binding:"required"`
	ValidUntil    time.Time  `json:"valid_until" binding:"required"`
	MaxUsage      int        `json:"max_usage" binding:"required,min=1"`
}

// ValidateCouponRequest 验证优惠券请求
type ValidateCouponRequest struct {
	Code     string `json:"code" binding:"required"`
	UserID   string `json:"user_id"`
}

// ValidateCouponResponse 验证优惠券响应
type ValidateCouponResponse struct {
	Valid        bool    `json:"valid"`
	DiscountAmount float64 `json:"discount_amount,omitempty"`
	TotalAmount  float64 `json:"total_amount,omitempty"`
	Message      string  `json:"message,omitempty"`
	Coupon       *Coupon `json:"coupon,omitempty"`
}
