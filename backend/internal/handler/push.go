package handler

import (
	"encoding/json"
	"net/http"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

// PushHandler 推送处理器
type PushHandler struct {
	pushRepo    *repository.PushRepository
}

// NewPushHandler 创建推送处理器
func NewPushHandler(pushRepo *repository.PushRepository) *PushHandler {
	return &PushHandler{
		pushRepo: pushRepo,
	}
}

// Subscribe 订阅推送
// POST /api/push/subscribe
func (h *PushHandler) Subscribe(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var req model.PushSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sub, err := h.pushRepo.Subscribe(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "subscribed successfully",
		"subscription": sub,
	})
}

// Unsubscribe 取消订阅
// POST /api/push/unsubscribe
func (h *PushHandler) Unsubscribe(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	err := h.pushRepo.Unsubscribe(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "unsubscribed successfully"})
}

// GetStatus 获取订阅状态
// GET /api/push/status
func (h *PushHandler) GetStatus(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	sub := h.pushRepo.GetByUserID(userID)
	c.JSON(http.StatusOK, gin.H{
		"subscribed": sub != nil,
	})
}

// SendPush 发送推送（内部调用或管理功能）
// POST /api/push/send
func (h *PushHandler) SendPush(c *gin.Context) {
	var req struct {
		UserIDs    []string       `json:"user_ids"`
		Payload    model.PushPayload `json:"payload"`
		Category   model.NotificationCategory `json:"category"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取订阅
	var subs []*model.PushSubscription
	if len(req.UserIDs) > 0 {
		for _, userID := range req.UserIDs {
			sub := h.pushRepo.GetByUserID(userID)
			if sub != nil {
				subs = append(subs, sub)
			}
		}
	} else {
		subs, _ = h.pushRepo.ListAll()
	}

	// 发送推送
	sent := 0
	for _, sub := range subs {
		err := h.sendToSubscription(sub, &req.Payload)
		if err == nil {
			sent++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"sent":     sent,
		"total":    len(subs),
	})
}

// sendToSubscription 发送推送到单个订阅
func (h *PushHandler) sendToSubscription(sub *model.PushSubscription, payload *model.PushPayload) error {
	// 构建 Web Push 载荷
	pushPayload := map[string]interface{}{
		"title": payload.Title,
		"body":  payload.Body,
		"icon":  payload.Icon,
		"badge": payload.Badge,
		"data":  payload.Data,
	}

	if payload.Tag != "" {
		pushPayload["tag"] = payload.Tag
	}
	if payload.URL != "" {
		pushPayload["url"] = payload.URL
	}

	jsonPayload, _ := json.Marshal(pushPayload)

	// TODO: 集成 web-push 库发送实际推送
	// 这里是一个占位实现
	_ = jsonPayload

	return nil
}

// SendOrderNotification 发送订单通知
func (h *PushHandler) SendOrderNotification(userID string, orderNo string, status string, locale string) {
	sub := h.pushRepo.GetByUserID(userID)
	if sub == nil {
		return
	}

	title := getOrderTitle(status, locale)
	body := getOrderBody(orderNo, status, locale)

	payload := &model.PushPayload{
		Title: title,
		Body:  body,
		Tag:   "order-" + orderNo,
		Data: map[string]interface{}{
			"order_no": orderNo,
			"status":   status,
		},
	}

	h.sendToSubscription(sub, payload)
}

// SendGroupBuyNotification 发送拼团通知
func (h *PushHandler) SendGroupBuyNotification(userID string, code string, result string, locale string) {
	sub := h.pushRepo.GetByUserID(userID)
	if sub == nil {
		return
	}

	title := getGroupBuyTitle(result, locale)
	body := getGroupBuyBody(code, result, locale)

	payload := &model.PushPayload{
		Title: title,
		Body:  body,
		Tag:   "group_buy-" + code,
		Data: map[string]interface{}{
			"code":   code,
			"result": result,
		},
	}

	h.sendToSubscription(sub, payload)
}

// 通知模板
func getOrderTitle(status string, locale string) string {
	templates := map[string]map[string]string{
		"zh": {
			"PAID":      "订单已支付",
			"PROCESSING": "订单处理中",
			"READY":     "订单已备好",
			"COMPLETED": "订单已完成",
		},
		"de": {
			"PAID":      "Bestellung bezahlt",
			"PROCESSING": "Bestellung wird bearbeitet",
			"READY":     "Bestellung abholbereit",
			"COMPLETED": "Bestellung abgeschlossen",
		},
		"en": {
			"PAID":      "Order paid",
			"PROCESSING": "Order processing",
			"READY":     "Order ready for pickup",
			"COMPLETED": "Order completed",
		},
	}
	if m, ok := templates[locale]; ok {
		if t, ok := m[status]; ok {
			return t
		}
	}
	return "Order update"
}

func getOrderBody(orderNo string, status string, locale string) string {
	templates := map[string]map[string]string{
		"zh": {
			"PAID":      "订单 " + orderNo + " 已支付，请等待处理",
			"PROCESSING": "订单 " + orderNo + " 正在处理中",
			"READY":     "订单 " + orderNo + " 已备好，请来取餐",
			"COMPLETED": "感谢您的订单 " + orderNo,
		},
		"de": {
			"PAID":      "Bestellung " + orderNo + " bezahlt, wird bearbeitet",
			"PROCESSING": "Bestellung " + orderNo + " wird bearbeitet",
			"READY":     "Bestellung " + orderNo + " abholbereit",
			"COMPLETED": "Vielen Dank für Ihre Bestellung " + orderNo,
		},
		"en": {
			"PAID":      "Order " + orderNo + " paid, processing now",
			"PROCESSING": "Order " + orderNo + " is being processed",
			"READY":     "Order " + orderNo + " is ready for pickup",
			"COMPLETED": "Thank you for your order " + orderNo,
		},
	}
	if m, ok := templates[locale]; ok {
		if t, ok := m[status]; ok {
			return t
		}
	}
	return "Order " + orderNo + " status: " + status
}

func getGroupBuyTitle(result string, locale string) string {
	templates := map[string]map[string]string{
		"zh": {
			"SUCCESS": "拼团成功！",
			"FAILED":  "拼团失败",
		},
		"de": {
			"SUCCESS": "Gruppenkauf erfolgreich!",
			"FAILED":  "Gruppenkauf fehlgeschlagen",
		},
		"en": {
			"SUCCESS": "Group buy successful!",
			"FAILED":  "Group buy failed",
		},
	}
	if m, ok := templates[locale]; ok {
		if t, ok := m[result]; ok {
			return t
		}
	}
	return "Group buy " + result
}

func getGroupBuyBody(code string, result string, locale string) string {
	templates := map[string]map[string]string{
		"zh": {
			"SUCCESS": "拼团码 " + code + " 已成团，感谢您的参与！",
			"FAILED":  "拼团码 " + code + " 未能在规定时间内成团，将自动退款",
		},
		"de": {
			"SUCCESS": "Gruppenkauf " + code + " war erfolgreich!",
			"FAILED":  "Gruppenkauf " + code + " ist abgelaufen",
		},
		"en": {
			"SUCCESS": "Group buy " + code + " is successful!",
			"FAILED":  "Group buy " + code + " has expired",
		},
	}
	if m, ok := templates[locale]; ok {
		if t, ok := m[result]; ok {
			return t
		}
	}
	return "Group buy " + code + " " + result
}

// APNS 占位（iOS 推送）- 未实现
type APNSConfig struct {
	KeyID    string
	TeamID   string
	BundleID string
	KeyPath  string
}

func sendAPNS(conf APNSConfig, deviceToken string, payload map[string]interface{}) error {
	// TODO: 实现 iOS APNS 推送
	_ = conf
	_ = deviceToken
	_ = payload
	return nil
}
