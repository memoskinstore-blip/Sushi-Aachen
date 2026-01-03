package handler

import (
	"net/http"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// AdminOrderHandler 管理员订单处理器
type AdminOrderHandler struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
}

// NewAdminOrderHandler 创建管理员订单处理器
func NewAdminOrderHandler(orderRepo *repository.OrderRepository, productRepo *repository.ProductRepository) *AdminOrderHandler {
	return &AdminOrderHandler{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

// List 订单列表 (Admin)
// GET /api/admin/orders
func (h *AdminOrderHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	orders, total, err := h.orderRepo.ListAdmin(page, pageSize, status, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders":    orders,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// Get 订单详情 (Admin)
// GET /api/admin/order/:id
func (h *AdminOrderHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	order, err := h.orderRepo.GetByIDAdmin(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if order == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// UpdateStatus 更新订单状态 (Admin)
// PUT /api/admin/order/:id/status
func (h *AdminOrderHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required,oneof=PROCESSING READY COMPLETED CANCELLED"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.orderRepo.UpdateStatus(id, model.OrderStatus(req.Status))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "order status updated"})
}

// GetStats 获取订单统计 (Admin)
// GET /api/admin/orders/stats
func (h *AdminOrderHandler) GetStats(c *gin.Context) {
	today := time.Now().Format("2006-01-02")
	todayStart := today + " 00:00:00"
	todayEnd := today + " 23:59:59"

	todayOrders, todayRevenue, err := h.orderRepo.GetStatsByDate(todayStart, todayEnd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	totalOrders, totalRevenue, err := h.orderRepo.GetAllStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"today_orders":   todayOrders,
		"today_revenue":  todayRevenue,
		"total_orders":   totalOrders,
		"total_revenue":  totalRevenue,
	})
}

// CancelOrder 取消订单 (Admin)
// POST /api/admin/order/:id/cancel
func (h *AdminOrderHandler) CancelOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	order, err := h.orderRepo.GetByIDAdmin(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if order == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	// 只有 PENDING 或 PROCESSING 状态的订单可以取消
	if order.Status != "PENDING" && order.Status != "PROCESSING" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order cannot be cancelled"})
		return
	}

	err = h.orderRepo.UpdateStatus(id, model.OrderStatusCancelled)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "order cancelled"})
}
