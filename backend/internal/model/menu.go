package model

import "time"

// MenuItem 菜单项结构
type MenuItem struct {
	ID             int               `json:"id"`
	Name           map[string]string `json:"name"`
	Description    map[string]string `json:"description"`
	OriginalPrice  float64           `json:"original_price"`
	SeckillPrice   *float64          `json:"seckill_price,omitempty"`
	StockStatus    string            `json:"stock_status"`
	ImageURL       string            `json:"image_url"`
}

// GetMockMenu 返回模拟菜单数据
func GetMockMenu() []MenuItem {
	seckillPrice := 9.99
	seckillPrice2 := 12.99

	return []MenuItem{
		{
			ID:            1,
			Name:          map[string]string{"zh": "三文鱼刺身", "de": "Lachs Sashimi", "en": "Salmon Sashimi"},
			Description:   map[string]string{"zh": "新鲜三文鱼", "de": "Frischer Lachs", "en": "Fresh salmon"},
			OriginalPrice: 12.99,
			SeckillPrice:  &seckillPrice,
			StockStatus:   "available",
			ImageURL:      "https://images.unsplash.com/photo-1579584425555-c3ce17fd4351?w=300",
		},
		{
			ID:            2,
			Name:          map[string]string{"zh": "鳗鱼寿司卷", "de": "Ebi Udon", "en": "Ebi Udon"},
			Description:   map[string]string{"zh": "鲜虾乌冬面", "de": "Frische Garnelen Udon", "en": "Fresh shrimp udon"},
			OriginalPrice: 14.99,
			SeckillPrice:  nil,
			StockStatus:   "available",
			ImageURL:      "https://images.unsplash.com/photo-1579871494447-9811cf80d66c?w=300",
		},
		{
			ID:            3,
			Name:          map[string]string{"zh": "天妇罗拼盘", "de": "Tempura Platte", "en": "Tempura Platter"},
			Description:   map[string]string{"zh": "酥脆天妇罗", "de": "Knusprige Tempura", "en": "Crispy tempura"},
			OriginalPrice: 16.99,
			SeckillPrice:  &seckillPrice2,
			StockStatus:   "coming_soon",
			ImageURL:      "https://images.unsplash.com/photo-1563245372-f21724e3856d?w=300",
		},
		{
			ID:            4,
			Name:          map[string]string{"zh": "拉面", "de": "Ramen", "en": "Ramen"},
			Description:   map[string]string{"zh": "日式豚骨拉面", "de": "Japanische Tonkotsu Ramen", "en": "Japanese tonkotsu ramen"},
			OriginalPrice: 13.99,
			SeckillPrice:  nil,
			StockStatus:   "sold_out",
			ImageURL:      "https://images.unsplash.com/photo-1569718212165-3a8278d5f624?w=300",
		},
	}
}

// GetProductByID 根据ID获取商品详情
func GetProductByID(id int) *Product {
	menu := GetMockMenu()
	for _, item := range menu {
		if item.ID == id {
			// 构建完整商品信息
			activityType := "none"
			var activityEndTime *time.Time
			if item.SeckillPrice != nil {
				activityType = "seckill"
				if item.StockStatus == "coming_soon" {
					// 模拟未来时间
					futureTime := time.Now().Add(24 * time.Hour)
					activityEndTime = &futureTime
				} else {
					// 模拟30分钟后结束
					endTime := time.Now().Add(30 * time.Minute)
					activityEndTime = &endTime
				}
			}

			return &Product{
				ID:              item.ID,
				Name:            item.Name,
				Description:     item.Description,
				OriginalPrice:   item.OriginalPrice,
				SeckillPrice:    item.SeckillPrice,
				StockStatus:     item.StockStatus,
				ActivityType:    activityType,
				ActivityEndTime: activityEndTime,
				Stock:           100,
				Images:          []string{item.ImageURL},
			}
		}
	}
	return nil
}