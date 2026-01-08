package handler

import (
	"fmt"
	"net/http"
	"os"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"
	"sushi-backend/internal/service"

	"github.com/gin-gonic/gin"
)

// PushHandler 推送处理器
type PushHandler struct {
	pushRepo       *repository.PushRepository
	webPushSvc     *service.WebPushService
	templateSvc    *service.NotificationTemplateService
}

// NewPushHandler 创建推送处理器
func NewPushHandler(pushRepo *repository.PushRepository) *PushHandler {
	// 从环境变量获取VAPID密钥
	vapidPrivateKey := os.Getenv("VAPID_PRIVATE_KEY")
	vapidPublicKey := os.Getenv("VAPID_PUBLIC_KEY")
	subject := os.Getenv("VAPID_SUBJECT")

	// 如果没有配置，使用默认值
	if vapidPrivateKey == "" {
		vapidPrivateKey = "default_private_key"
	}
	if vapidPublicKey == "" {
		vapidPublicKey = "default_public_key"
	}
	if subject == "" {
		subject = "mailto:contact@sushiaachen.de"
	}

	webPushSvc := service.NewWebPushService(vapidPrivateKey, vapidPublicKey, subject)
	templateSvc := service.NewNotificationTemplateService()

	return &PushHandler{
		pushRepo:    pushRepo,
		webPushSvc:  webPushSvc,
		templateSvc: templateSvc,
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
	// 设置默认图标和徽章
	if payload.Icon == "" {
		payload.Icon = "/icons/icon-192.svg"
	}
	if payload.Badge == "" {
		payload.Badge = "/icons/icon-192.svg"
	}

	// 使用Web Push服务发送
	err := h.webPushSvc.SendNotification(sub, payload)
	if err != nil {
		// 记录错误但不中断
		fmt.Printf("Failed to send push to %s: %v\n", sub.Endpoint, err)
		return err
	}

	return nil
}

// SendOrderNotification 发送订单通知
func (h *PushHandler) SendOrderNotification(userID string, orderNo string, status string, locale string) {
	sub := h.pushRepo.GetByUserID(userID)
	if sub == nil {
		return
	}

	data := service.NotificationData{
		OrderNo: orderNo,
		Status:  status,
	}

	title, body := h.templateSvc.GetOrderNotification(data, locale)

	payload := &model.PushPayload{
		Title: title,
		Body:  body,
		Tag:   "order-" + orderNo,
		Data: map[string]interface{}{
			"order_no": orderNo,
			"status":   status,
			"url":      "/orders/" + orderNo,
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

	data := service.NotificationData{
		Code:   code,
		Result: result,
	}

	title, body := h.templateSvc.GetGroupBuyNotification(data, locale)

	payload := &model.PushPayload{
		Title: title,
		Body:  body,
		Tag:   "group_buy-" + code,
		Data: map[string]interface{}{
			"code":   code,
			"result": result,
			"url":    "/groupbuy/" + code,
		},
	}

	h.sendToSubscription(sub, payload)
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
