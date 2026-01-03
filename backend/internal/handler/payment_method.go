package handler

import (
	"net/http"

	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

// PaymentMethodHandler 支付方式处理器
type PaymentMethodHandler struct {
	repo *repository.PaymentMethodRepository
}

// NewPaymentMethodHandler 创建支付方式处理器
func NewPaymentMethodHandler(repo *repository.PaymentMethodRepository) *PaymentMethodHandler {
	return &PaymentMethodHandler{repo: repo}
}

// List 获取所有支付方式
// GET /api/admin/payment-methods
func (h *PaymentMethodHandler) List(c *gin.Context) {
	methods, err := h.repo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to fetch payment methods: " + err.Error(),
		})
		return
	}

	// 转换为响应格式
	responses := make([]model.PaymentMethodResponse, 0, len(methods))
	for _, m := range methods {
		resp, err := m.ToResponse()
		if err != nil {
			continue
		}
		responses = append(responses, *resp)
	}

	c.JSON(http.StatusOK, gin.H{
		"code":             0,
		"message":          "success",
		"payment_methods": responses,
	})
}

// Get 获取单个支付方式
// GET /api/admin/payment-methods/:id
func (h *PaymentMethodHandler) Get(c *gin.Context) {
	id, err := repository.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid payment method ID",
		})
		return
	}

	m, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to fetch payment method: " + err.Error(),
		})
		return
	}

	if m == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    4040,
			"message": "Payment method not found",
		})
		return
	}

	resp, err := m.ToResponse()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to process payment method: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":            0,
		"message":         "success",
		"payment_method": resp,
	})
}

// Create 创建支付方式
// POST /api/admin/payment-methods
func (h *PaymentMethodHandler) Create(c *gin.Context) {
	var req model.PaymentMethodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	// 验证支付类型
	if !repository.ValidatePaymentType(req.PaymentType) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4001,
			"message": "Invalid payment type",
		})
		return
	}

	// 检查是否已存在
	exists, err := h.repo.Exists(req.PaymentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to check payment method: " + err.Error(),
		})
		return
	}
	if exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4002,
			"message": "Payment type already exists",
		})
		return
	}

	m, err := h.repo.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to create payment method: " + err.Error(),
		})
		return
	}

	resp, _ := m.ToResponse()

	c.JSON(http.StatusCreated, gin.H{
		"code":            0,
		"message":         "success",
		"payment_method": resp,
	})
}

// Update 更新支付方式
// PUT /api/admin/payment-methods/:id
func (h *PaymentMethodHandler) Update(c *gin.Context) {
	id, err := repository.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid payment method ID",
		})
		return
	}

	var req model.PaymentMethodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	// 验证支付类型
	if !repository.ValidatePaymentType(req.PaymentType) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4001,
			"message": "Invalid payment type",
		})
		return
	}

	// 检查是否存在
	existing, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to fetch payment method: " + err.Error(),
		})
		return
	}
	if existing == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    4040,
			"message": "Payment method not found",
		})
		return
	}

	m, err := h.repo.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to update payment method: " + err.Error(),
		})
		return
	}

	resp, _ := m.ToResponse()

	c.JSON(http.StatusOK, gin.H{
		"code":            0,
		"message":         "success",
		"payment_method": resp,
	})
}

// Toggle 切换启用状态
// PATCH /api/admin/payment-methods/:id/toggle
func (h *PaymentMethodHandler) Toggle(c *gin.Context) {
	id, err := repository.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid payment method ID",
		})
		return
	}

	isEnabled, err := h.repo.ToggleEnabled(id)
	if err != nil {
		if err.Error() == "payment method not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    4040,
				"message": "Payment method not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to toggle payment method: " + err.Error(),
		})
		return
	}

	status := "enabled"
	if !isEnabled {
		status = "disabled"
	}

	c.JSON(http.StatusOK, gin.H{
		"code":     0,
		"message":  "success",
		"status":   status,
		"is_enabled": isEnabled,
	})
}

// Delete 删除支付方式
// DELETE /api/admin/payment-methods/:id
func (h *PaymentMethodHandler) Delete(c *gin.Context) {
	id, err := repository.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid payment method ID",
		})
		return
	}

	// 检查是否存在
	existing, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to fetch payment method: " + err.Error(),
		})
		return
	}
	if existing == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    4040,
			"message": "Payment method not found",
		})
		return
	}

	// 检查是否有关联订单（防止误删）
	// TODO: 实现订单关联检查

	err = h.repo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to delete payment method: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
	})
}

// Reorder 重新排序
// PUT /api/admin/payment-methods/reorder
func (h *PaymentMethodHandler) Reorder(c *gin.Context) {
	var req model.ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	if len(req.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4001,
			"message": "No payment method IDs provided",
		})
		return
	}

	err := h.repo.Reorder(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to reorder payment methods: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
	})
}

// GetPublicMethods 获取公开的支付方式（供结账使用）
// GET /api/payment/methods
func (h *PaymentMethodHandler) GetPublicMethods(c *gin.Context) {
	methods, err := h.repo.GetEnabled()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to fetch payment methods: " + err.Error(),
		})
		return
	}

	// 转换为响应格式
	responses := make([]model.PaymentMethodResponse, 0, len(methods))
	for _, m := range methods {
		resp, err := m.ToResponse()
		if err != nil {
			continue
		}
		responses = append(responses, *resp)
	}

	c.JSON(http.StatusOK, gin.H{
		"code":             0,
		"message":          "success",
		"payment_methods": responses,
	})
}

// IsPaymentEnabled 检查支付方式是否启用
func (h *PaymentMethodHandler) IsPaymentEnabled(paymentType string) (bool, error) {
	m, err := h.repo.GetByType(paymentType)
	if err != nil {
		return false, err
	}
	if m == nil {
		// 如果数据库中没有，默认为启用（向后兼容）
		return true, nil
	}
	return m.IsEnabled, nil
}