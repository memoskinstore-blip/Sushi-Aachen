package handler

import (
	"net/http"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CouponHandler 优惠券处理器
type CouponHandler struct {
	couponRepo   *repository.CouponRepository
	orderRepo    *repository.OrderRepository
	productRepo  *repository.ProductRepository
}

// NewCouponHandler 创建优惠券处理器
func NewCouponHandler(couponRepo *repository.CouponRepository, orderRepo *repository.OrderRepository, productRepo *repository.ProductRepository) *CouponHandler {
	return &CouponHandler{
		couponRepo:   couponRepo,
		orderRepo:    orderRepo,
		productRepo:  productRepo,
	}
}

// Create 创建优惠券 (Admin)
// POST /api/admin/coupon
func (h *CouponHandler) Create(c *gin.Context) {
	var req model.CreateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证时间
	if req.ValidFrom.After(req.ValidUntil) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "valid_from must be before valid_until"})
		return
	}

	// 验证百分比折扣
	if req.Type == model.CouponTypePercentage && req.Value > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "percentage discount cannot exceed 100"})
		return
	}

	adminID := c.GetString("admin_id")
	coupon, err := h.couponRepo.Create(&req, adminID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, coupon)
}

// List 优惠券列表 (Admin)
// GET /api/admin/coupons
func (h *CouponHandler) List(c *gin.Context) {
	coupons, _ := h.couponRepo.List()
	c.JSON(http.StatusOK, gin.H{
		"coupons": coupons,
		"total":   len(coupons),
	})
}

// ParseID 解析ID
func ParseID(idStr string) int64 {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0
	}
	return id
}

// Deactivate 停用优惠券 (Admin)
// PUT /api/admin/coupon/:id/deactivate
func (h *CouponHandler) Deactivate(c *gin.Context) {
	id := ParseID(c.Param("id"))
	if id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid coupon id"})
		return
	}

	err := h.couponRepo.Deactivate(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "coupon deactivated"})
}

// Validate 验证优惠券
// POST /api/coupon/validate
func (h *CouponHandler) Validate(c *gin.Context) {
	var req model.ValidateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	coupon, err := h.couponRepo.ValidateForUser(req.Code, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ValidateCouponResponse{
			Valid:   false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.ValidateCouponResponse{
		Valid:    true,
		Coupon:   coupon,
		Message:  "coupon valid",
	})
}

// Apply 应用优惠券到订单
// POST /api/coupon/apply
func (h *CouponHandler) Apply(c *gin.Context) {
	var req struct {
		Code      string  `json:"code" binding:"required"`
		OrderID   int64   `json:"order_id" binding:"required"`
		CartTotal float64 `json:"cart_total" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	coupon, err := h.couponRepo.ValidateForUser(req.Code, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查最低订单金额
	if req.CartTotal < coupon.MinOrderAmount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "minimum order amount not met"})
		return
	}

	// 计算折扣
	var discountAmount float64
	if coupon.Type == model.CouponTypePercentage {
		discountAmount = req.CartTotal * coupon.Value / 100
		if coupon.MaxDiscount != nil && discountAmount > *coupon.MaxDiscount {
			discountAmount = *coupon.MaxDiscount
		}
	} else {
		discountAmount = coupon.Value
	}

	// 确保折扣不超过订单总额
	if discountAmount > req.CartTotal {
		discountAmount = req.CartTotal
	}

	// 标记优惠券已使用
	err = h.couponRepo.Use(coupon.ID, userID, req.OrderID, discountAmount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":           true,
		"discount_amount": discountAmount,
		"final_amount":    req.CartTotal - discountAmount,
		"coupon":          coupon,
	})
}

// Available 获取用户可用的优惠券列表
// GET /api/coupons/available
func (h *CouponHandler) Available(c *gin.Context) {
	userID := c.GetString("user_id")
	coupons, _ := h.couponRepo.ListActive()

	// 过滤掉用户已使用的
	available := make([]*model.Coupon, 0)
	for _, coupon := range coupons {
		_, err := h.couponRepo.ValidateForUser(coupon.Code, userID)
		if err == nil {
			available = append(available, coupon)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"coupons": available,
		"total":   len(available),
	})
}

// Refund 退还优惠券（订单取消时）
// POST /api/coupon/refund
func (h *CouponHandler) Refund(c *gin.Context) {
	var req struct {
		CouponID int64  `json:"coupon_id" binding:"required"`
		UserID   string `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.couponRepo.Refund(req.CouponID, req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "coupon refunded"})
}
