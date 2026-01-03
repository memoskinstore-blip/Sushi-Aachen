package model

import (
	"database/sql"
	"encoding/json"
	"time"
)

// PaymentMethodConfig 支付方式配置（数据库存储）
type PaymentMethodConfig struct {
	ID            int64           `json:"id"`
	PaymentType   string          `json:"payment_type"`
	Name          json.RawMessage `json:"name"`          // JSON: {"zh": "", "de": "", "en": ""}
	Description   json.RawMessage `json:"description,omitempty"` // JSON: {"zh": "", "de": "", "en": ""}
	Icon          string          `json:"icon,omitempty"`
	DisplayOrder  int             `json:"display_order"`
	IsEnabled     bool            `json:"is_enabled"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// PaymentMethodRequest 创建/更新支付方式请求
type PaymentMethodRequest struct {
	PaymentType   string          `json:"payment_type" binding:"required"`
	Name          json.RawMessage `json:"name" binding:"required"`
	Description   json.RawMessage `json:"description,omitempty"`
	Icon          string          `json:"icon,omitempty"`
	DisplayOrder  int             `json:"display_order"`
	IsEnabled     bool            `json:"is_enabled"`
}

// PaymentMethodResponse 支付方式响应
type PaymentMethodResponse struct {
	ID           int64           `json:"id"`
	PaymentType  string          `json:"payment_type"`
	Name         map[string]string `json:"name"`
	Description  map[string]string `json:"description,omitempty"`
	Icon         string          `json:"icon,omitempty"`
	DisplayOrder int             `json:"display_order"`
	IsEnabled    bool            `json:"is_enabled"`
}

// ToResponse 转换为API响应格式
func (p *PaymentMethodConfig) ToResponse() (*PaymentMethodResponse, error) {
	name := make(map[string]string)
	if p.Name != nil {
		if err := json.Unmarshal(p.Name, &name); err != nil {
			name = map[string]string{"de": string(p.Name)}
		}
	}

	description := make(map[string]string)
	if p.Description != nil {
		if err := json.Unmarshal(p.Description, &description); err != nil {
			description = map[string]string{"de": string(p.Description)}
		}
	}

	return &PaymentMethodResponse{
		ID:           p.ID,
		PaymentType:  p.PaymentType,
		Name:         name,
		Description:  description,
		Icon:         p.Icon,
		DisplayOrder: p.DisplayOrder,
		IsEnabled:    p.IsEnabled,
	}, nil
}

// NameMap 获取本地化名称
func (p *PaymentMethodConfig) NameMap() (map[string]string, error) {
	name := make(map[string]string)
	if p.Name != nil {
		if err := json.Unmarshal(p.Name, &name); err != nil {
			return nil, err
		}
	}
	return name, nil
}

// DescriptionMap 获取本地化描述
func (p *PaymentMethodConfig) DescriptionMap() (map[string]string, error) {
	if p.Description == nil {
		return nil, nil
	}
	desc := make(map[string]string)
	if err := json.Unmarshal(p.Description, &desc); err != nil {
		return nil, err
	}
	return desc, nil
}

// ReorderRequest 重新排序请求
type ReorderRequest struct {
	IDs []int64 `json:"ids" binding:"required"`
}

// GetEnabledPaymentMethods 获取启用的支付方式（带默认值）
func GetDefaultPaymentMethods() []PaymentMethodConfig {
	return []PaymentMethodConfig{
		{
			PaymentType:  "cash",
			Name:         []byte(`{"zh":"现金支付","de":"Barzahlung","en":"Cash"}`),
			Description:  []byte(`{"zh":"取货时现金支付","de":"Bezahlung bei Abholung","en":"Pay with cash on pickup"}`),
			Icon:         "cash",
			DisplayOrder: 1,
			IsEnabled:    true,
		},
		{
			PaymentType:  "paypal",
			Name:         []byte(`{"zh":"PayPal","de":"PayPal","en":"PayPal"}`),
			Description:  []byte(`{"zh":"在线支付","de":"Online-Zahlung","en":"Online payment"}`),
			Icon:         "paypal",
			DisplayOrder: 2,
			IsEnabled:    true,
		},
		{
			PaymentType:  "wechat",
			Name:         []byte(`{"zh":"微信支付","de":"WeChat Pay","en":"WeChat Pay"}`),
			Description:  []byte(`{"zh":"到店扫码支付","de":"QR-Code scannen und bezahlen","en":"Scan QR code and pay in store"}`),
			Icon:         "wechat",
			DisplayOrder: 3,
			IsEnabled:    false,
		},
		{
			PaymentType:  "alipay",
			Name:         []byte(`{"zh":"支付宝","de":"Alipay","en":"Alipay"}`),
			Description:  []byte(`{"zh":"到店扫码支付","de":"QR-Code scannen und bezahlen","en":"Scan QR code and pay in store"}`),
			Icon:         "alipay",
			DisplayOrder: 4,
			IsEnabled:    false,
		},
	}
}

// ScanPaymentMethods 从数据库扫描结果填充
func (p *PaymentMethodConfig) Scan(row *sql.Row) error {
	return row.Scan(
		&p.ID,
		&p.PaymentType,
		&p.Name,
		&p.Description,
		&p.Icon,
		&p.DisplayOrder,
		&p.IsEnabled,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
}