package handler

import (
	"net/http"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"
	"time"

	"github.com/gin-gonic/gin"
)

// GroupBuyHandler 拼团处理器
type GroupBuyHandler struct {
	groupBuyRepo *repository.GroupBuyRepository
	orderRepo    *repository.OrderRepository
	productRepo  *repository.ProductRepository
	couponRepo   *repository.CouponRepository
}

// NewGroupBuyHandler 创建拼团处理器
func NewGroupBuyHandler(groupBuyRepo *repository.GroupBuyRepository, orderRepo *repository.OrderRepository, productRepo *repository.ProductRepository, couponRepo *repository.CouponRepository) *GroupBuyHandler {
	return &GroupBuyHandler{
		groupBuyRepo: groupBuyRepo,
		orderRepo:    orderRepo,
		productRepo:  productRepo,
		couponRepo:   couponRepo,
	}
}

// getProductName 获取产品名称（当前语言）
func getProductName(product *model.Product) string {
	lang := "zh" // 默认中文
	name, ok := product.Name[lang]
	if !ok {
		// 尝试其他可用语言
		for _, n := range product.Name {
			return n
		}
	}
	return name
}

// Create 创建拼团（从订单创建）
// POST /api/group/create
func (h *GroupBuyHandler) Create(c *gin.Context) {
	var req model.CreateGroupBuyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证商品存在
	product, err := h.productRepo.GetByID(req.ProductID)
	if err != nil || product == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	userID := c.GetString("user_id")
	userName := c.GetString("user_name")

	// 创建拼团记录
	groupBuy, err := h.groupBuyRepo.Create(&req, 0, userID, userName, getProductName(product))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 返回拼团信息和分享链接
	c.JSON(http.StatusCreated, gin.H{
		"group_buy": groupBuy,
		"share_url": "/group/join/" + groupBuy.Code,
		"share_code": groupBuy.Code,
	})
}

// Join 加入拼团
// POST /api/group/join/:code
func (h *GroupBuyHandler) Join(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "group buy code required"})
		return
	}

	groupBuy := h.groupBuyRepo.FindByCode(code)
	if groupBuy == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group buy not found"})
		return
	}

	// 检查拼团状态
	if groupBuy.Status != model.GroupBuyStatusActive {
		c.JSON(http.StatusBadRequest, gin.H{"error": "group buy is not active"})
		return
	}

	// 检查是否过期
	if time.Now().After(groupBuy.ExpiresAt) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "group buy has expired"})
		return
	}

	var req model.JoinGroupBuyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	userName := c.GetString("user_name")

	// 创建订单
	order, err := h.orderRepo.CreateGroupBuyOrder(userID, groupBuy.ProductID, groupBuy.Price, req.CartItems, req.PaymentMethod)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 加入拼团
	participant, err := h.groupBuyRepo.Join(groupBuy.ID, userID, userName, order.ID, "pending")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 返回订单信息
	c.JSON(http.StatusCreated, gin.H{
		"order":       order,
		"group_buy":   groupBuy,
		"participant": participant,
		"share_url":   "/group/join/" + groupBuy.Code,
	})
}

// Get 获取拼团详情
// GET /api/group/:code
func (h *GroupBuyHandler) Get(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "group buy code required"})
		return
	}

	groupBuy := h.groupBuyRepo.FindByCode(code)
	if groupBuy == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group buy not found"})
		return
	}

	participants, _ := h.groupBuyRepo.GetParticipants(groupBuy.ID)
	timeRemaining := int64(time.Until(groupBuy.ExpiresAt).Seconds())
	if timeRemaining < 0 {
		timeRemaining = 0
	}

	c.JSON(http.StatusOK, model.GroupBuyResponse{
		GroupBuy:      groupBuy,
		Participants:  participants,
		TimeRemaining: timeRemaining,
	})
}

// GetMy 获取我的拼团
// GET /api/group/my
func (h *GroupBuyHandler) GetMy(c *gin.Context) {
	userID := c.GetString("user_id")
	groupBuys, _ := h.groupBuyRepo.FindByUser(userID)

	c.JSON(http.StatusOK, gin.H{
		"group_buys": groupBuys,
		"total":      len(groupBuys),
	})
}

// GetStats 获取拼团统计
// GET /api/group/stats
func (h *GroupBuyHandler) GetStats(c *gin.Context) {
	total, active, success, _ := h.groupBuyRepo.GetStats()
	c.JSON(http.StatusOK, gin.H{
		"total":      total,
		"active":     active,
		"success":    success,
		"success_rate": func() float64 {
			if total == 0 {
				return 0
			}
			return float64(success) / float64(total) * 100
		}(),
	})
}

// NotifyGroupBuyStatus 通知拼团状态变化
func (h *GroupBuyHandler) NotifyGroupBuyStatus(groupBuyID int64, status model.GroupBuyStatus) {
	groupBuy := h.groupBuyRepo.FindByID(groupBuyID)
	if groupBuy == nil {
		return
	}

	participants, _ := h.groupBuyRepo.GetParticipants(groupBuyID)
	for _, p := range participants {
		// TODO: 发送推送通知
		_ = p
	}
}
