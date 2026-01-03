package model

import "time"

// PushSubscription 推送订阅模型
type PushSubscription struct {
	ID        int64     `json:"id"`
	UserID    string    `json:"user_id"`
	Endpoint  string    `json:"endpoint"`
	P256dh    string    `json:"p256dh"`
	Auth      string    `json:"auth"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PushSubscriptionRequest 订阅请求
type PushSubscriptionRequest struct {
	Endpoint string `json:"endpoint" binding:"required"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

// PushConfig 推送配置响应
type PushConfig struct {
	PublicKey string `json:"public_key"`
}

// NotificationCategory 通知类别
type NotificationCategory string

const (
	NotificationOrder     NotificationCategory = "order"      // 订单通知
	NotificationGroupBuy  NotificationCategory = "group_buy"  // 拼团通知
	NotificationPromo     NotificationCategory = "promo"      // 促销通知
)

// NotificationPreference 用户通知偏好
type NotificationPreference struct {
	UserID          string               `json:"user_id"`
	OrderEnabled    bool                 `json:"order_enabled"`
	GroupBuyEnabled bool                 `json:"group_buy_enabled"`
	PromoEnabled    bool                 `json:"promo_enabled"`
	UpdatedAt       time.Time            `json:"updated_at"`
}

// PushPayload 推送消息载荷
type PushPayload struct {
	Title     string                 `json:"title"`
	Body      string                 `json:"body"`
	Icon      string                 `json:"icon,omitempty"`
	Badge     string                 `json:"badge,omitempty"`
	URL       string                 `json:"url,omitempty"`
	Tag       string                 `json:"tag,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
}
