package model

import "time"

// GroupBuyStatus 拼团状态
type GroupBuyStatus string

const (
	GroupBuyStatusPending  GroupBuyStatus = "PENDING"  // 待支付（发起人未支付）
	GroupBuyStatusActive   GroupBuyStatus = "ACTIVE"   // 进行中
	GroupBuyStatusSuccess  GroupBuyStatus = "SUCCESS"  // 成功
	GroupBuyStatusFailed   GroupBuyStatus = "FAILED"   // 失败（超时）
)

// GroupBuy 拼团模型
type GroupBuy struct {
	ID              int64          `json:"id"`
	Code            string         `json:"code"` // 8位邀请码
	OrderID         int64          `json:"order_id"`
	ProductID       int            `json:"product_id"`
	ProductName     string         `json:"product_name"`
	InitiatorUserID string         `json:"initiator_user_id"`
	TargetQuantity  int            `json:"target_quantity"` // 目标人数
	CurrentQuantity int            `json:"current_quantity"` // 当前人数
	Price           float64        `json:"price"` // 拼团价
	OriginalPrice   float64        `json:"original_price"` // 原价
	ExpiresAt       time.Time      `json:"expires_at"`
	Status          GroupBuyStatus `json:"status"`
	SuccessAt       *time.Time     `json:"success_at,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
}

// GroupBuyParticipant 拼团参与者
type GroupBuyParticipant struct {
	ID            int64     `json:"id"`
	GroupBuyID    int64     `json:"group_buy_id"`
	UserID        string    `json:"user_id"`
	UserName      string    `json:"user_name"`
	OrderID       int64     `json:"order_id"`
	JoinedAt      time.Time `json:"joined_at"`
	PaymentStatus string    `json:"payment_status"` // pending, paid, refunded
}

// CreateGroupBuyRequest 创建拼团请求
type CreateGroupBuyRequest struct {
	ProductID      int     `json:"product_id" binding:"required"`
	TargetQuantity int     `json:"target_quantity" binding:"required,min=2,max=10"`
	Price          float64 `json:"price" binding:"required,gt=0"`
	DurationMinutes int    `json:"duration_minutes" binding:"required,min=30,max=1440"` // 30分钟到24小时
}

// JoinGroupBuyRequest 加入拼团请求
type JoinGroupBuyRequest struct {
	CartItems    []CartItem `json:"cart_items" binding:"required,min=1"`
	PaymentMethod PaymentMethod `json:"payment_method" binding:"required,oneof=stripe paypal cash"`
}

// GroupBuyResponse 拼团响应
type GroupBuyResponse struct {
	GroupBuy      *GroupBuy              `json:"group_buy"`
	Participants  []*GroupBuyParticipant `json:"participants"`
	TimeRemaining int64                  `json:"time_remaining_seconds"` // 剩余秒数
}

// GroupBuyListResponse 拼团列表响应
type GroupBuyListResponse struct {
	GroupBuys     []*GroupBuy `json:"group_buys"`
	Total         int         `json:"total"`
	ActiveCount   int         `json:"active_count"`
	SuccessCount  int         `json:"success_count"`
}
