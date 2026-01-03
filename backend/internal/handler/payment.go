package handler

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PaymentMethod 支付方式类型
type PaymentMethod string

const (
	PaymentMethodPayPal PaymentMethod = "paypal"
	PaymentMethodCash   PaymentMethod = "cash"
	PaymentMethodWeChat PaymentMethod = "wechat"
	PaymentMethodAlipay PaymentMethod = "alipay"
)

// PaymentHandler 支付处理器
type PaymentHandler struct {
	orderRepo           *repository.OrderRepository
	paymentMethodRepo   *repository.PaymentMethodRepository
	paypalClientID      string
	paypalSecret        string
	wechatAppID         string
	wechatMchID         string
	wechatApiKey        string
	alipayAppID         string
	alipayPrivateKey    string
	alipayPublicKey     string
}

// NewPaymentHandler 创建支付处理器
func NewPaymentHandler(orderRepo *repository.OrderRepository, paymentMethodRepo *repository.PaymentMethodRepository) *PaymentHandler {
	return &PaymentHandler{
		orderRepo:           orderRepo,
		paymentMethodRepo:   paymentMethodRepo,
		paypalClientID:      os.Getenv("PAYPAL_CLIENT_ID"),
		paypalSecret:        os.Getenv("PAYPAL_CLIENT_SECRET"),
		wechatAppID:         os.Getenv("WECHAT_APP_ID"),
		wechatMchID:         os.Getenv("WECHAT_MCH_ID"),
		wechatApiKey:        os.Getenv("WECHAT_API_KEY"),
		alipayAppID:         os.Getenv("ALIPAY_APP_ID"),
		alipayPrivateKey:    os.Getenv("ALIPAY_PRIVATE_KEY"),
		alipayPublicKey:     os.Getenv("ALIPAY_PUBLIC_KEY"),
	}
}

// Initialize 初始化支付
// POST /api/payment/initialize
func (h *PaymentHandler) Initialize(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    4010,
			"message": "Unauthorized",
		})
		return
	}

	var req model.InitializePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	order, err := h.orderRepo.GetByID(req.OrderID, userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to get order: " + err.Error(),
		})
		return
	}
	if order == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    4040,
			"message": "Order not found",
		})
		return
	}

	if order.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{
			"code":    4030,
			"message": "Forbidden",
		})
		return
	}

	if order.Status != model.OrderStatusPending {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4003,
			"message": "Order is not pending payment",
		})
		return
	}

	// 验证支付方式是否已启用（如果paymentMethodRepo可用）
	if h.paymentMethodRepo != nil {
		pm, err := h.paymentMethodRepo.GetByType(string(order.PaymentMethod))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    5000,
				"message": "Failed to validate payment method",
			})
			return
		}
		if pm == nil || !pm.IsEnabled {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    4005,
				"message": "Payment method is not available",
			})
			return
		}
	}

	switch order.PaymentMethod {
	case model.PaymentMethodPayPal:
		h.initializePayPalPayment(c, order)
	case model.PaymentMethodCash:
		h.confirmCashPayment(c, order)
	case model.PaymentMethodWeChat:
		h.initializeWeChatPayment(c, order)
	case model.PaymentMethodAlipay:
		h.initializeAlipayPayment(c, order)
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4004,
			"message": "Unknown payment method",
		})
	}
}

// initializePayPalPayment 初始化 PayPal 支付
func (h *PaymentHandler) initializePayPalPayment(c *gin.Context, order *model.Order) {
	payPalOrderID := uuid.New().String()
	h.orderRepo.UpdatePayPalOrderID(order.ID, payPalOrderID)

	baseURL := os.Getenv("FRONTEND_URL")
	if baseURL == "" {
		baseURL = "http://localhost:5173"
	}

	approvalURL := fmt.Sprintf("%s/payment/paypal/callback?order_id=%d&paypal_order_id=%s",
		baseURL, order.ID, payPalOrderID)

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"approval_url":    approvalURL,
			"paypal_order_id": payPalOrderID,
			"order_no":        order.OrderNo,
			"amount":          order.TotalAmount,
			"currency":        "EUR",
			"expires_at":      order.PaymentExpiresAt,
		},
	})
}

// PayPalCallback PayPal支付回调
// GET /api/payment/paypal/callback
func (h *PaymentHandler) PayPalCallback(c *gin.Context) {
	orderID := c.Query("order_id")
	paypalOrderID := c.Query("paypal_order_id")

	if orderID == "" || paypalOrderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Missing parameters",
		})
		return
	}

	id, _ := strconv.ParseInt(orderID, 10, 64)

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"order_id":        id,
			"paypal_order_id": paypalOrderID,
			"status":          "pending_verification",
		},
	})
}

// ConfirmPayPalPayment 确认PayPal支付成功（由前端调用）
// POST /api/payment/paypal/confirm
func (h *PaymentHandler) ConfirmPayPalPayment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    4010,
			"message": "Unauthorized",
		})
		return
	}

	var req struct {
		OrderID        int64  `json:"order_id" binding:"required"`
		PayPalOrderID  string `json:"paypal_order_id" binding:"required"`
		PayerID        string `json:"payer_id"`
		PayerEmail     string `json:"payer_email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	order, err := h.orderRepo.GetByOrderNo(fmt.Sprintf("%d", req.OrderID))
	if err != nil || order == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    4040,
			"message": "Order not found",
		})
		return
	}

	if order.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{
			"code":    4030,
			"message": "Forbidden",
		})
		return
	}

	now := time.Now()
	order.Status = model.OrderStatusPaid
	order.PaidAt = &now
	order.TransactionID = &req.PayPalOrderID
	h.orderRepo.UpdateOrder(order)

	estimatedReady := time.Now().Add(15 * time.Minute)

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"order_id":   order.ID,
			"order_no":   order.OrderNo,
			"status":     model.OrderStatusPaid,
			"payment_method": model.PaymentMethodPayPal,
			"transaction_id": req.PayPalOrderID,
			"pickup_info": model.PickupInfo{
				StoreAddress:     "Templergraben 55, 52062 Aachen",
				StoreName:        "Sushi Aachen",
				PickupCode:       *order.PickupCode,
				PickupHours:      "11:00 - 21:00",
				EstimatedReady:   estimatedReady.Format(time.RFC3339),
			},
		},
	})
}

// confirmCashPayment 确认现金支付
func (h *PaymentHandler) confirmCashPayment(c *gin.Context, order *model.Order) {
	h.orderRepo.UpdateStatus(order.ID, model.OrderStatusProcessing)

	estimatedReady := time.Now().Add(15 * time.Minute)

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"order_id":   order.ID,
			"order_no":   order.OrderNo,
			"status":     model.OrderStatusProcessing,
			"payment_method": model.PaymentMethodCash,
			"pickup_info": model.PickupInfo{
				StoreAddress:     "Templergraben 55, 52062 Aachen",
				StoreName:        "Sushi Aachen",
				PickupCode:       *order.PickupCode,
				PickupHours:      "11:00 - 21:00",
				EstimatedReady:   estimatedReady.Format(time.RFC3339),
			},
			"payment_instruction": "请在取货时现金支付",
		},
	})
}

// initializeWeChatPayment 初始化微信支付（生成支付码）
func (h *PaymentHandler) initializeWeChatPayment(c *gin.Context, order *model.Order) {
	paymentCode := generatePaymentCode("WECHAT", order.OrderNo)
	transactionID := fmt.Sprintf("WX_%s", paymentCode)
	h.orderRepo.UpdateTransactionID(order.ID, transactionID)

	wechatQRURL := fmt.Sprintf("weixin://wxpay/bizpayurl?pr=%s", paymentCode)

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"payment_type":     "qrcode",
			"qr_code_url":      wechatQRURL,
			"qr_code_image":    fmt.Sprintf("/api/payment/qrcode/%s", paymentCode),
			"transaction_id":   transactionID,
			"order_no":         order.OrderNo,
			"amount":           order.TotalAmount,
			"description":      fmt.Sprintf("Sushi Aachen Order #%s", order.OrderNo),
			"expires_at":       order.PaymentExpiresAt,
			"instruction":      "请使用微信扫描二维码完成支付",
		},
	})
}

// initializeAlipayPayment 初始化支付宝支付（生成支付码）
func (h *PaymentHandler) initializeAlipayPayment(c *gin.Context, order *model.Order) {
	paymentCode := generatePaymentCode("ALIPAY", order.OrderNo)
	transactionID := fmt.Sprintf("ALI_%s", paymentCode)
	h.orderRepo.UpdateTransactionID(order.ID, transactionID)

	alipayQRURL := fmt.Sprintf("alipayqr://platformapi/startapp?saId=10000007&clientVersion=3.7.0.0718&qrcode=%s",
		fmt.Sprintf("/api/payment/alipay/qrcode/%s", paymentCode))

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"payment_type":     "qrcode",
			"qr_code_url":      alipayQRURL,
			"qr_code_image":    fmt.Sprintf("/api/payment/qrcode/%s", paymentCode),
			"transaction_id":   transactionID,
			"order_no":         order.OrderNo,
			"amount":           order.TotalAmount,
			"description":      fmt.Sprintf("Sushi Aachen Order #%s", order.OrderNo),
			"expires_at":       order.PaymentExpiresAt,
			"instruction":      "请使用支付宝扫描二维码完成支付",
		},
	})
}

// generatePaymentCode 生成支付码
func generatePaymentCode(prefix, orderNo string) string {
	randomBytes := make([]byte, 8)
	rand.Read(randomBytes)
	randomStr := base64.URLEncoding.EncodeToString(randomBytes)[:12]
	return fmt.Sprintf("%s_%s_%s", prefix, orderNo, randomStr)
}

// GetPaymentQRCode 获取支付二维码图片
// GET /api/payment/qcode/:code
func (h *PaymentHandler) GetPaymentQRCode(c *gin.Context) {
	code := c.Param("code")
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"code":          code,
			"qr_code_data":  fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=%s", code),
		},
	})
}

// WeChatWebhook 微信支付回调
// POST /api/payment/wechat/webhook
func (h *PaymentHandler) WeChatWebhook(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 4000, "message": "Invalid request"})
		return
	}

	transactionID := fmt.Sprintf("%v", payload["transaction_id"])
	if transactionID == "" {
		c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
		return
	}

	order, err := h.orderRepo.GetByTransactionID(transactionID)
	if err != nil || order == nil {
		c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
		return
	}

	if order.Status == model.OrderStatusPending {
		now := time.Now()
		order.Status = model.OrderStatusPaid
		order.PaidAt = &now
		h.orderRepo.UpdateOrder(order)
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
}

// AlipayWebhook 支付宝回调
// POST /api/payment/alipay/webhook
func (h *PaymentHandler) AlipayWebhook(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 4000, "message": "Invalid request"})
		return
	}

	transactionID := fmt.Sprintf("%v", payload["trade_no"])
	if transactionID == "" {
		c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
		return
	}

	order, err := h.orderRepo.GetByTransactionID(transactionID)
	if err != nil || order == nil {
		c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
		return
	}

	if order.Status == model.OrderStatusPending {
		now := time.Now()
		order.Status = model.OrderStatusPaid
		order.PaidAt = &now
		h.orderRepo.UpdateOrder(order)
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
}

// GetPaymentConfig 获取支付配置（供前端使用）
// GET /api/payment/config
func (h *PaymentHandler) GetPaymentConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"supported_methods": []string{"cash", "paypal", "wechat", "alipay"},
			"paypal_client_id":  h.paypalClientID,
			"store_address":     "Templergraben 55, 52062 Aachen",
			"store_name":        "Sushi Aachen",
		},
	})
}

// CancelPayment 取消支付
// POST /api/payment/cancel
func (h *PaymentHandler) CancelPayment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 4010, "message": "Unauthorized"})
		return
	}

	var req struct {
		OrderID int64 `json:"order_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 4000, "message": "Invalid request"})
		return
	}

	order, err := h.orderRepo.GetByOrderNo(fmt.Sprintf("%d", req.OrderID))
	if err != nil || order == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 4040, "message": "Order not found"})
		return
	}

	if order.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"code": 4030, "message": "Forbidden"})
		return
	}

	h.orderRepo.UpdateStatus(order.ID, model.OrderStatusCancelled)

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"order_id": order.ID,
			"status":   model.OrderStatusCancelled,
		},
	})
}

// VerifyPaymentStatus 查询支付状态
// GET /api/payment/status/:order_id
func (h *PaymentHandler) VerifyPaymentStatus(c *gin.Context) {
	orderID := c.Param("order_id")
	id, _ := strconv.ParseInt(orderID, 10, 64)

	order, err := h.orderRepo.GetByIDSimple(id)
	if err != nil || order == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 4040, "message": "Order not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"order_id":        order.ID,
			"order_no":        order.OrderNo,
			"status":          order.Status,
			"payment_method":  order.PaymentMethod,
			"transaction_id":  order.TransactionID,
			"paid_at":         order.PaidAt,
		},
	})
}

// 生成订单号
func generateOrderNo() string {
	timestamp := time.Now().Format("20060102150405")
	randomStr := strings.ReplaceAll(uuid.New().String()[:8], "-", "")
	return fmt.Sprintf("ORD%s%s", timestamp, randomStr)
}

// ByteToHex 将字节转换为十六进制字符串
func ByteToHex(data []byte) string {
	return fmt.Sprintf("%x", data)
}