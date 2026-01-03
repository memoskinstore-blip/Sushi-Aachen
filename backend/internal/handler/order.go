package handler

import (
	"net/http"
	"strconv"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"
	"time"

	"github.com/gin-gonic/gin"
)

// OrderHandler 订单处理器
type OrderHandler struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
}

// NewOrderHandler 创建订单处理器
func NewOrderHandler(orderRepo *repository.OrderRepository, productRepo *repository.ProductRepository) *OrderHandler {
	return &OrderHandler{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

// Create 创建订单
// POST /api/order
func (h *OrderHandler) Create(c *gin.Context) {
	// 获取用户ID (从 JWT 中间件)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    4010,
			"message": "Unauthorized",
		})
		return
	}

	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4000,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	// 验证支付方式
	if req.PaymentMethod != model.PaymentMethodPayPal &&
		req.PaymentMethod != model.PaymentMethodCash &&
		req.PaymentMethod != model.PaymentMethodWeChat &&
		req.PaymentMethod != model.PaymentMethodAlipay {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4004,
			"message": "Invalid payment method. Supported: paypal, cash, wechat, alipay",
		})
		return
	}

	// 获取商品信息
	var orderItems []model.OrderItem
	var insufficientStock []int

	for _, item := range req.CartItems {
		product, err := h.productRepo.GetByID(item.ProductID)
		if err != nil || product == nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    4040,
				"message": "Product not found: " + strconv.Itoa(item.ProductID),
			})
			return
		}

		// 检查库存
		if product.Stock < item.Quantity {
			insufficientStock = append(insufficientStock, item.ProductID)
			continue
		}

		// 计算价格 (秒杀价或原价)
		unitPrice := product.OriginalPrice
		if product.SeckillPrice != nil && product.ActivityType == "seckill" {
			unitPrice = *product.SeckillPrice
		}

		// 获取图片URL，处理空数组情况
		imageURL := ""
		if len(product.Images) > 0 {
			imageURL = product.Images[0]
		}

		orderItems = append(orderItems, model.OrderItem{
			ProductID:   item.ProductID,
			ProductName: product.Name,
			ProductDesc: product.Description,
			ImageURL:    imageURL,
			Quantity:    item.Quantity,
			UnitPrice:   unitPrice,
			TotalPrice:  unitPrice * float64(item.Quantity),
			CreatedAt:   time.Now(),
		})
	}

	// 如果有库存不足的商品
	if len(insufficientStock) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4001,
			"message": "Insufficient stock",
			"data": gin.H{
				"products": insufficientStock,
			},
		})
		return
	}

	// 计算订单金额
	var totalAmount, originalAmount float64
	for _, item := range orderItems {
		totalAmount += item.TotalPrice
		originalAmount += item.UnitPrice * float64(item.Quantity)
	}

	// 判断是否需要库存扣减（秒杀或库存紧张时使用事务扣减）
	needsStockDeduct := false
	for _, item := range orderItems {
		for _, cartItem := range req.CartItems {
			if cartItem.ProductID == item.ProductID && cartItem.Quantity > 0 {
				needsStockDeduct = true
				break
			}
		}
	}

	var order *model.Order
	var err error

	if needsStockDeduct {
		// 使用库存扣减方式创建订单
		order, err = h.orderRepo.CreateWithStockDeduct(userID.(string), &req, orderItems)
	} else {
		// 普通订单创建
		order, err = h.orderRepo.Create(&req, userID.(string), orderItems)
	}

	if err != nil {
		// 检查是否是库存不足错误
		if err.Error()[:4] == "insu" || err.Error()[:4] == "Insu" || 
		   (err.Error()[:8] == "stock v" || err.Error()[:12] == "stock valida") {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    4001,
				"message": "Insufficient stock, some products may have been sold out",
				"data": gin.H{
					"error": err.Error(),
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to create order: " + err.Error(),
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to create order: " + err.Error(),
		})
		return
	}

	// 计算预计完成时间
	estimatedReady := time.Now().Add(20 * time.Minute)
	order.EstimatedReady = &estimatedReady

	c.JSON(http.StatusCreated, gin.H{
		"code": 0,
		"data": model.OrderResponse{
			OrderID:     order.ID,
			OrderNo:     order.OrderNo,
			Status:      order.Status,
			Payment: model.PaymentResponse{
				Method:    order.PaymentMethod,
				Status:    "pending",
				ExpiresAt: order.PaymentExpiresAt,
			},
			TotalAmount: totalAmount,
			ItemCount:   len(orderItems),
			CreatedAt:   order.CreatedAt,
		},
	})
}

// List 获取订单列表
// GET /api/orders
func (h *OrderHandler) List(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    4010,
			"message": "Unauthorized",
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	orders, total, err := h.orderRepo.ListByUser(userID.(string), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to get orders",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": model.OrderListResponse{
			Orders: orders,
			Pagination: model.Pagination{
				Page:     page,
				PageSize: pageSize,
				Total:    total,
			},
		},
	})
}

// Get 获取订单详情
// GET /api/order/:id
func (h *OrderHandler) Get(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    4010,
			"message": "Unauthorized",
		})
		return
	}

	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "Invalid order ID",
		})
		return
	}

	order, err := h.orderRepo.GetByID(orderID, userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to get order",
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

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": order,
	})
}

// Confirm 确认订单完成（取货或送达）
// POST /api/order/:id/confirm
func (h *OrderHandler) Confirm(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    4010,
			"message": "Unauthorized",
		})
		return
	}

	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "Invalid order ID",
		})
		return
	}

	// 获取订单详情
	order, err := h.orderRepo.GetByID(orderID, userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5000,
			"message": "Failed to get order",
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

	// 验证订单状态：只有 PAID 或 PROCESSING 状态的订单可以确认完成
	if order.Status != model.OrderStatusPaid && order.Status != model.OrderStatusProcessing {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4002,
			"message": "Order cannot be confirmed. Current status: " + string(order.Status),
			"data": gin.H{
				"current_status": order.Status,
				"allowed_status": []string{"PAID", "PROCESSING"},
			},
		})
		return
	}

	// 更新订单状态为已完成
	now := time.Now()
	err = h.orderRepo.ConfirmOrder(orderID, &now)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5001,
			"message": "Failed to confirm order: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "Order confirmed successfully",
		"data": gin.H{
			"order_id":     orderID,
			"order_no":     order.OrderNo,
			"status":       model.OrderStatusCompleted,
			"completed_at": now.Format(time.RFC3339),
		},
	})
}