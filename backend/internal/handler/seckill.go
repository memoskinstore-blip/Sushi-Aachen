package handler

import (
	"net/http"
	"sushi-backend/internal/repository"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// SeckillHandler 秒杀处理器
type SeckillHandler struct {
	productRepo *repository.ProductRepository
}

// NewSeckillHandler 创建秒杀处理器
func NewSeckillHandler(productRepo *repository.ProductRepository) *SeckillHandler {
	return &SeckillHandler{
		productRepo: productRepo,
	}
}

// SeckillProduct 秒杀商品响应
type SeckillProduct struct {
	ID              int               `json:"id"`
	Name            map[string]string `json:"name"`
	Description     map[string]string `json:"description"`
	OriginalPrice   float64           `json:"original_price"`
	SeckillPrice    float64           `json:"seckill_price"`
	Discount        float64           `json:"discount"`
	Stock           int               `json:"stock"`
	StockPercent    int               `json:"stock_percent"`
	ActivityEndTime string            `json:"activity_end_time"`
	Images          []string          `json:"images"`
}

// List 获取当前秒杀商品列表
// GET /api/seckill
func (h *SeckillHandler) List(c *gin.Context) {
	now := time.Now()

	// 获取所有秒杀活动中的商品
	products, err := h.productRepo.GetByActivityType("seckill")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to get seckill products",
		})
		return
	}

	// 过滤出还在活动有效期内的商品
	var seckillProducts []SeckillProduct
	for _, p := range products {
		// 检查活动是否过期
		if p.ActivityEndTime != nil && p.ActivityEndTime.Before(now) {
			continue
		}

		// 检查是否有秒杀价
		if p.SeckillPrice == nil {
			continue
		}

		seckillPrice := *p.SeckillPrice
		discount := ((p.OriginalPrice - seckillPrice) / p.OriginalPrice) * 100

		// 估算初始库存（假设初始库存为 100，用于计算百分比）
		initialStock := 100
		stockPercent := 100
		if initialStock > 0 && p.Stock < initialStock {
			stockPercent = (p.Stock * 100) / initialStock
		}

		activityEndTime := ""
		if p.ActivityEndTime != nil {
			activityEndTime = p.ActivityEndTime.Format(time.RFC3339)
		}

		seckillProducts = append(seckillProducts, SeckillProduct{
			ID:              p.ID,
			Name:            p.Name,
			Description:     p.Description,
			OriginalPrice:   p.OriginalPrice,
			SeckillPrice:    seckillPrice,
			Discount:        discount,
			Stock:           p.Stock,
			StockPercent:    stockPercent,
			ActivityEndTime: activityEndTime,
			Images:          p.Images,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"products":  seckillProducts,
			"count":     len(seckillProducts),
			"server_now": now.Format(time.RFC3339),
		},
	})
}

// Get 获取秒杀商品详情
// GET /api/seckill/:id
func (h *SeckillHandler) Get(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid product ID",
		})
		return
	}

	product, err := h.productRepo.GetByID(int(productID))
	if err != nil || product == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    4040,
			"message": "Product not found",
		})
		return
	}

	// 验证是否是秒杀商品
	if product.ActivityType != "seckill" || product.SeckillPrice == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4001,
			"message": "Product is not a seckill product",
		})
		return
	}

	now := time.Now()
	// 检查活动是否过期
	if product.ActivityEndTime != nil && product.ActivityEndTime.Before(now) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4002,
			"message": "Seckill activity has ended",
		})
		return
	}

	seckillPrice := *product.SeckillPrice
	discount := ((product.OriginalPrice - seckillPrice) / product.OriginalPrice) * 100

	activityEndTime := ""
	if product.ActivityEndTime != nil {
		activityEndTime = product.ActivityEndTime.Format(time.RFC3339)
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": SeckillProduct{
			ID:              product.ID,
			Name:            product.Name,
			Description:     product.Description,
			OriginalPrice:   product.OriginalPrice,
			SeckillPrice:    seckillPrice,
			Discount:        discount,
			Stock:           product.Stock,
			StockPercent:    product.Stock * 10, // 假设初始100，最大1000%
			ActivityEndTime: activityEndTime,
			Images:          product.Images,
		},
	})
}

// ValidateStock 验证秒杀库存（用于下单前预检查）
// POST /api/seckill/validate
type ValidateStockRequest struct {
	ProductID int `json:"product_id" binding:"required"`
	Quantity  int `json:"quantity" binding:"required,min=1"`
}

func (h *SeckillHandler) ValidateStock(c *gin.Context) {
	var req ValidateStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	product, err := h.productRepo.GetByID(req.ProductID)
	if err != nil || product == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    4040,
			"message": "Product not found",
		})
		return
	}

	now := time.Now()
	// 检查活动是否过期
	if product.ActivityEndTime != nil && product.ActivityEndTime.Before(now) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4002,
			"message": "Seckill activity has ended",
		})
		return
	}

	// 检查库存
	if product.Stock < req.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4001,
			"message": "Insufficient stock",
			"data": gin.H{
				"available": product.Stock,
				"requested": req.Quantity,
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "Stock available",
		"data": gin.H{
			"available": product.Stock,
		},
	})
}

// DeductStock 扣减秒杀库存（用于下单成功后）
// POST /api/seckill/deduct
type DeductStockRequest struct {
	ProductID int `json:"product_id" binding:"required"`
	Quantity  int `json:"quantity" binding:"required,min=1"`
}

// SeckillStockResponse 库存扣减响应
type SeckillStockResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (h *SeckillHandler) DeductStock(c *gin.Context) {
	var req DeductStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	// 使用数据库事务确保原子性
	tx, err := h.productRepo.BeginTx()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to start transaction",
		})
		return
	}
	defer tx.Rollback()

	// 检查并扣减库存
	err = h.productRepo.DeductStock(tx, req.ProductID, req.Quantity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4001,
			"message": "Failed to deduct stock: " + err.Error(),
		})
		return
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5001,
			"message": "Failed to commit transaction",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "Stock deducted successfully",
		"data": SeckillStockResponse{
			Success: true,
			Message: "Stock deducted successfully",
		},
	})
}

// RestoreStock 恢复秒杀库存（用于订单取消或支付超时时）
// POST /api/seckill/restore
type RestoreStockRequest struct {
	ProductID int `json:"product_id" binding:"required"`
	Quantity  int `json:"quantity" binding:"required,min=1"`
}

func (h *SeckillHandler) RestoreStock(c *gin.Context) {
	var req RestoreStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	// 使用数据库事务
	tx, err := h.productRepo.BeginTx()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to start transaction",
		})
		return
	}
	defer tx.Rollback()

	err = h.productRepo.RestoreStock(tx, req.ProductID, req.Quantity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5001,
			"message": "Failed to restore stock: " + err.Error(),
		})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5002,
			"message": "Failed to commit transaction",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "Stock restored successfully",
	})
}

// GetCountdown 获取秒杀倒计时信息
// GET /api/seckill/countdown
type CountdownInfo struct {
	HasActive bool   `json:"has_active"`
	NextTime  string `json:"next_time,omitempty"`
}

func (h *SeckillHandler) GetCountdown(c *gin.Context) {
	now := time.Now()

	products, err := h.productRepo.GetByActivityType("seckill")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to get seckill products",
		})
		return
	}

	// 查找最近的活动结束时间
	var nearestEndTime *time.Time
	for _, p := range products {
		if p.ActivityEndTime != nil && p.ActivityEndTime.After(now) {
			if nearestEndTime == nil || p.ActivityEndTime.Before(*nearestEndTime) {
				nearestEndTime = p.ActivityEndTime
			}
		}
	}

	response := CountdownInfo{
		HasActive: false,
	}
	if nearestEndTime != nil {
		response.HasActive = true
		response.NextTime = nearestEndTime.Format(time.RFC3339)
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": response,
	})
}
