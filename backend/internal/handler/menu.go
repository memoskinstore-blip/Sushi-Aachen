package handler

import (
	"net/http"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MenuHandler struct {
	productRepo *repository.ProductRepository
}

func NewMenuHandler(productRepo *repository.ProductRepository) *MenuHandler {
	return &MenuHandler{productRepo: productRepo}
}

// GetMenu 返回菜单列表（顾客端）
func (h *MenuHandler) GetMenu(c *gin.Context) {
	// 尝试从数据库获取所有活跃商品
	if h.productRepo != nil {
		products, err := h.productRepo.ListActive()
		if err == nil && len(products) > 0 {
			// 转换为MenuItem格式
			menuItems := make([]model.MenuItem, len(products))
			for i, p := range products {
				imageURL := ""
				if len(p.Images) > 0 {
					imageURL = p.Images[0]
				}
				menuItems[i] = model.MenuItem{
					ID:            p.ID,
					Name:          p.Name,
					Description:   p.Description,
					OriginalPrice: p.OriginalPrice,
					SeckillPrice:  p.SeckillPrice,
					StockStatus:   p.StockStatus,
					ImageURL:      imageURL,
				}
			}
			c.JSON(200, gin.H{
				"code":    0,
				"message": "success",
				"data":    menuItems,
			})
			return
		}
	}

	// 数据库查询失败或无数据，返回错误
	c.JSON(http.StatusInternalServerError, gin.H{
		"code":    500,
		"message": "Failed to load menu",
	})
	return
}

// GetProduct 返回商品详情
func (h *MenuHandler) GetProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "Invalid product ID",
		})
		return
	}

	// 优先使用真实数据库
	if h.productRepo != nil {
		product, dbErr := h.productRepo.GetByID(id)
		if dbErr == nil && product != nil {
			c.JSON(http.StatusOK, gin.H{
				"code": 0,
				"data": product,
			})
			return
		}
	}

	// 回退到模拟数据
	product := model.GetProductByID(id)
	if product == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "Product not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": product,
	})
}
