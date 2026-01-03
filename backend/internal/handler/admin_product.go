package handler

import (
	"encoding/json"
	"net/http"
	"sushi-backend/internal/repository"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// AdminProductHandler 管理员商品处理器
type AdminProductHandler struct {
	productRepo *repository.ProductRepository
}

// NewAdminProductHandler 创建管理员商品处理器
func NewAdminProductHandler(productRepo *repository.ProductRepository) *AdminProductHandler {
	return &AdminProductHandler{
		productRepo: productRepo,
	}
}

// CreateProductRequest 创建商品请求
type CreateProductRequest struct {
	Name            map[string]string `json:"name" binding:"required"`
	Description     map[string]string `json:"description"`
	OriginalPrice   float64           `json:"original_price" binding:"required,gt=0"`
	SeckillPrice    *float64          `json:"seckill_price"`
	Stock           int               `json:"stock" binding:"required,gte=0"`
	ActivityType    string            `json:"activity_type"` // none, seckill, group_buy
	ActivityEndTime *time.Time        `json:"activity_end_time"`
	Images          []string          `json:"images"`
}

// UpdateProductRequest 更新商品请求
type UpdateProductRequest struct {
	Name            map[string]string `json:"name"`
	Description     map[string]string `json:"description"`
	OriginalPrice   *float64          `json:"original_price"`
	SeckillPrice    *float64          `json:"seckill_price"`
	Stock           *int              `json:"stock"`
	ActivityType    string            `json:"activity_type"`
	ActivityEndTime *time.Time        `json:"activity_end_time"`
	Images          []string          `json:"images"`
}

// Create 创建商品 (Admin)
// POST /api/admin/product
func (h *AdminProductHandler) Create(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证活动类型
	validActivityTypes := map[string]bool{"none": true, "seckill": true, "group_buy": true}
	if !validActivityTypes[req.ActivityType] {
		req.ActivityType = "none"
	}

	// 计算库存状态
	stockStatus := "available"
	if req.Stock == 0 {
		stockStatus = "sold_out"
	}

	// 序列化 JSON
	nameJSON, _ := json.Marshal(req.Name)
	descJSON, _ := json.Marshal(req.Description)
	imagesJSON, _ := json.Marshal(req.Images)

	result, err := h.productRepo.Create(nameJSON, descJSON, req.OriginalPrice, req.SeckillPrice, stockStatus, req.ActivityType, req.ActivityEndTime, req.Stock, imagesJSON)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// List 获取商品列表 (Admin)
// GET /api/admin/products
func (h *AdminProductHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	category := c.Query("category")
	activityType := c.Query("activity_type")

	products, total, err := h.productRepo.ListAdmin(page, pageSize, category, activityType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"total":    total,
		"page":     page,
		"page_size": pageSize,
	})
}

// Get 获取商品详情 (Admin)
// GET /api/admin/product/:id
func (h *AdminProductHandler) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	product, err := h.productRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if product == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}

// Update 更新商品 (Admin)
// PUT /api/admin/product/:id
func (h *AdminProductHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	var req repository.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.productRepo.UpdateAdmin(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "product updated"})
}

// Delete 删除商品 (Admin) - 软删除
// DELETE /api/admin/product/:id
func (h *AdminProductHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	err = h.productRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "product deleted"})
}

// SetActivity 设置活动 (Admin)
// POST /api/admin/product/:id/activity
func (h *AdminProductHandler) SetActivity(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	var req struct {
		ActivityType    string    `json:"activity_type" binding:"required,oneof=none seckill group_buy"`
		ActivityEndTime *time.Time `json:"activity_end_time"`
		SeckillPrice    *float64   `json:"seckill_price"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.productRepo.SetActivity(id, req.ActivityType, req.ActivityEndTime, req.SeckillPrice)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "activity set"})
}

// GetStats 获取商品统计 (Admin)
// GET /api/admin/products/stats
func (h *AdminProductHandler) GetStats(c *gin.Context) {
	total, active, outOfStock, err := h.productRepo.GetStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total":       total,
		"active":      active,
		"out_of_stock": outOfStock,
	})
}
