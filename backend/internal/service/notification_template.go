package service

// NotificationTemplateService 通知模板服务
type NotificationTemplateService struct{}

// NewNotificationTemplateService 创建通知模板服务
func NewNotificationTemplateService() *NotificationTemplateService {
	return &NotificationTemplateService{}
}

// NotificationData 通知数据
type NotificationData struct {
	OrderNo   string
	Status    string
	Code      string
	Result    string
	ProductName string
	Discount   string
	ExpiresAt string
}

// GetOrderNotification 获取订单通知
func (s *NotificationTemplateService) GetOrderNotification(data NotificationData, locale string) (title, body string) {
	templates := map[string]map[string]map[string]string{
		"zh": {
			"PAID": {
				"title": "订单已支付",
				"body":  "订单 " + data.OrderNo + " 已支付，请等待处理",
			},
			"PROCESSING": {
				"title": "订单处理中",
				"body":  "订单 " + data.OrderNo + " 正在处理中",
			},
			"READY": {
				"title": "订单已备好",
				"body":  "订单 " + data.OrderNo + " 已备好，请来取餐",
			},
			"COMPLETED": {
				"title": "订单已完成",
				"body":  "感谢您的订单 " + data.OrderNo + "，期待再次光临！",
			},
			"CANCELLED": {
				"title": "订单已取消",
				"body":  "订单 " + data.OrderNo + " 已取消",
			},
		},
		"de": {
			"PAID": {
				"title": "Bestellung bezahlt",
				"body":  "Bestellung " + data.OrderNo + " bezahlt, wird bearbeitet",
			},
			"PROCESSING": {
				"title": "Bestellung wird bearbeitet",
				"body":  "Bestellung " + data.OrderNo + " wird bearbeitet",
			},
			"READY": {
				"title": "Bestellung abholbereit",
				"body":  "Bestellung " + data.OrderNo + " ist abholbereit",
			},
			"COMPLETED": {
				"title": "Bestellung abgeschlossen",
				"body":  "Vielen Dank für Ihre Bestellung " + data.OrderNo,
			},
			"CANCELLED": {
				"title": "Bestellung storniert",
				"body":  "Bestellung " + data.OrderNo + " wurde storniert",
			},
		},
		"en": {
			"PAID": {
				"title": "Order paid",
				"body":  "Order " + data.OrderNo + " paid, processing now",
			},
			"PROCESSING": {
				"title": "Order processing",
				"body":  "Order " + data.OrderNo + " is being processed",
			},
			"READY": {
				"title": "Order ready for pickup",
				"body":  "Order " + data.OrderNo + " is ready for pickup",
			},
			"COMPLETED": {
				"title": "Order completed",
				"body":  "Thank you for your order " + data.OrderNo,
			},
			"CANCELLED": {
				"title": "Order cancelled",
				"body":  "Order " + data.OrderNo + " has been cancelled",
			},
		},
	}

	if localeTemplates, ok := templates[locale]; ok {
		if statusTemplate, ok := localeTemplates[data.Status]; ok {
			return statusTemplate["title"], statusTemplate["body"]
		}
	}

	// 默认英文
	return "Order update", "Order " + data.OrderNo + " status: " + data.Status
}

// GetGroupBuyNotification 获取团购通知
func (s *NotificationTemplateService) GetGroupBuyNotification(data NotificationData, locale string) (title, body string) {
	templates := map[string]map[string]map[string]string{
		"zh": {
			"SUCCESS": {
				"title": "拼团成功！",
				"body":  "拼团码 " + data.Code + " 已成团，感谢您的参与！",
			},
			"FAILED": {
				"title": "拼团失败",
				"body":  "拼团码 " + data.Code + " 未能在规定时间内成团，将自动退款",
			},
		},
		"de": {
			"SUCCESS": {
				"title": "Gruppenkauf erfolgreich!",
				"body":  "Gruppenkauf " + data.Code + " war erfolgreich!",
			},
			"FAILED": {
				"title": "Gruppenkauf fehlgeschlagen",
				"body":  "Gruppenkauf " + data.Code + " ist abgelaufen",
			},
		},
		"en": {
			"SUCCESS": {
				"title": "Group buy successful!",
				"body":  "Group buy " + data.Code + " is successful!",
			},
			"FAILED": {
				"title": "Group buy failed",
				"body":  "Group buy " + data.Code + " has expired",
			},
		},
	}

	if localeTemplates, ok := templates[locale]; ok {
		if resultTemplate, ok := localeTemplates[data.Result]; ok {
			return resultTemplate["title"], resultTemplate["body"]
		}
	}

	return "Group buy " + data.Result, "Group buy " + data.Code + " " + data.Result
}

// GetSeckillNotification 获取秒杀通知
func (s *NotificationTemplateService) GetSeckillNotification(data NotificationData, locale string) (title, body string) {
	templates := map[string]map[string]string{
		"zh": {
			"title": "秒杀活动即将开始",
			"body":  data.ProductName + " 秒杀活动将在5分钟后开始，请做好准备！",
		},
		"de": {
			"title": "Blitzverkauf beginnt bald",
			"body":  data.ProductName + " Blitzverkauf beginnt in 5 Minuten!",
		},
		"en": {
			"title": "Flash sale starting soon",
			"body":  data.ProductName + " flash sale starts in 5 minutes!",
		},
	}

	if template, ok := templates[locale]; ok {
		return template["title"], template["body"]
	}

	return "Flash sale starting", data.ProductName + " flash sale starts soon"
}

// GetCouponNotification 获取优惠券通知
func (s *NotificationTemplateService) GetCouponNotification(data NotificationData, locale string) (title, body string) {
	templates := map[string]map[string]string{
		"zh": {
			"title": "您收到一张优惠券",
			"body":  "优惠券 " + data.Code + " 已到账，优惠 " + data.Discount + "，有效期至 " + data.ExpiresAt,
		},
		"de": {
			"title": "Sie haben einen Gutschein erhalten",
			"body":  "Gutschein " + data.Code + " erhalten, " + data.Discount + " Rabatt, gültig bis " + data.ExpiresAt,
		},
		"en": {
			"title": "You received a coupon",
			"body":  "Coupon " + data.Code + " received, " + data.Discount + " off, valid until " + data.ExpiresAt,
		},
	}

	if template, ok := templates[locale]; ok {
		return template["title"], template["body"]
	}

	return "Coupon received", "Coupon " + data.Code + " received"
}