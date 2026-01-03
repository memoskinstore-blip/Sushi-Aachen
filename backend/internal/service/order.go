package service

import (
	"errors"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"
	"time"
)

// OrderService 订单服务
type OrderService struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
}

// NewOrderService 创建订单服务
func NewOrderService(orderRepo *repository.OrderRepository, productRepo *repository.ProductRepository) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

// ValidationError 验证错误
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// CreateOrderInput 创建订单输入
type CreateOrderInput struct {
	CartItems     []CartItemInput
	PaymentMethod model.PaymentMethod
	CustomerInfo  model.CustomerInfo
	Note          *string
	UserID        string
}

// CartItemInput 购物车项输入
type CartItemInput struct {
	ProductID int
	Quantity  int
}

// OrderResult 订单创建结果
type OrderResult struct {
	Order           *model.Order
	OrderItems      []model.OrderItem
	TotalAmount     float64
	OriginalAmount  float64
	DiscountAmount  float64
	EstimatedReady  *time.Time
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(input *CreateOrderInput) (*OrderResult, error) {
	// 验证支付方式
	if err := s.validatePaymentMethod(input.PaymentMethod); err != nil {
		return nil, err
	}

	// 验证购物车
	if len(input.CartItems) == 0 {
		return nil, &ValidationError{Field: "cart_items", Message: "Cart cannot be empty"}
	}

	// 获取商品并计算价格
	var orderItems []model.OrderItem
	var insufficientStock []int
	var totalAmount, originalAmount float64

	for _, item := range input.CartItems {
		product, err := s.productRepo.GetByID(item.ProductID)
		if err != nil || product == nil {
			return nil, &ValidationError{Field: "product", Message: "Product not found: " + string(rune(item.ProductID))}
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

		// 获取图片URL
		imageURL := ""
		if len(product.Images) > 0 {
			imageURL = product.Images[0]
		}

		itemTotal := unitPrice * float64(item.Quantity)
		orderItems = append(orderItems, model.OrderItem{
			ProductID:    item.ProductID,
			ProductName:  product.Name,
			ProductDesc:  product.Description,
			ImageURL:     imageURL,
			Quantity:     item.Quantity,
			UnitPrice:    unitPrice,
			TotalPrice:   itemTotal,
			CreatedAt:    time.Now(),
		})

		totalAmount += itemTotal
		originalAmount += product.OriginalPrice * float64(item.Quantity)
	}

	// 检查库存不足
	if len(insufficientStock) > 0 {
		return nil, &ValidationError{
			Field:   "stock",
			Message: "Insufficient stock for products",
		}
	}

	// 验证最低订单金额
	if totalAmount < 5.0 {
		return nil, &ValidationError{
			Field:   "total_amount",
			Message: "Minimum order amount is 5 EUR",
		}
	}

	// 创建订单请求
	req := model.CreateOrderRequest{
		CartItems:     input.CartItems,
		PaymentMethod: input.PaymentMethod,
		CustomerInfo:  input.CustomerInfo,
		Note:          input.Note,
	}

	// 创建订单
	order, err := s.orderRepo.Create(&req, input.UserID, orderItems)
	if err != nil {
		return nil, &ValidationError{
			Field:   "order",
			Message: "Failed to create order: " + err.Error(),
		}
	}

	// 计算预计完成时间
	estimatedReady := time.Now().Add(20 * time.Minute)
	order.EstimatedReady = &estimatedReady

	return &OrderResult{
		Order:          order,
		OrderItems:     orderItems,
		TotalAmount:    totalAmount,
		OriginalAmount: originalAmount,
		DiscountAmount: originalAmount - totalAmount,
		EstimatedReady: &estimatedReady,
	}, nil
}

// validatePaymentMethod 验证支付方式
func (s *OrderService) validatePaymentMethod(method model.PaymentMethod) error {
	validMethods := []model.PaymentMethod{
		model.PaymentMethodPayPal,
		model.PaymentMethodCash,
		model.PaymentMethodWeChat,
		model.PaymentMethodAlipay,
	}

	for _, m := range validMethods {
		if method == m {
			return nil
		}
	}

	return &ValidationError{
		Field:   "payment_method",
		Message: "Invalid payment method. Supported: paypal, cash, wechat, alipay",
	}
}

// GetOrdersByUser 获取用户订单列表
func (s *OrderService) GetOrdersByUser(userID string, page, pageSize int) ([]model.OrderListItem, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}

	return s.orderRepo.ListByUser(userID, page, pageSize)
}

// GetOrderDetail 获取订单详情
func (s *OrderService) GetOrderDetail(orderID int64, userID string) (*model.Order, error) {
	order, err := s.orderRepo.GetByID(orderID, userID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("order not found")
	}
	return order, nil
}

// ConfirmOrder 确认订单完成
func (s *OrderService) ConfirmOrder(orderID int64, userID string) error {
	order, err := s.orderRepo.GetByID(orderID, userID)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("order not found")
	}

	// 验证订单状态
	if order.Status != model.OrderStatusPaid && order.Status != model.OrderStatusProcessing {
		return &ValidationError{
			Field:   "status",
			Message: "Order cannot be confirmed. Current status: " + string(order.Status),
		}
	}

	now := time.Now()
	return s.orderRepo.ConfirmOrder(orderID, &now)
}

// GetAllOrders 获取所有订单（管理员）
func (s *OrderService) GetAllOrders(page, pageSize int, status string) ([]model.OrderListItem, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	return s.orderRepo.ListAll(page, pageSize, status)
}

// UpdateOrderStatus 更新订单状态（管理员）
func (s *OrderService) UpdateOrderStatus(orderID int64, newStatus model.OrderStatus) error {
	// 验证状态转换
	validTransitions := map[model.OrderStatus][]model.OrderStatus{
		model.OrderStatusPending:    {model.OrderStatusProcessing, model.OrderStatusCancelled},
		model.OrderStatusProcessing: {model.OrderStatusReady, model.OrderStatusCompleted, model.OrderStatusCancelled},
		model.OrderStatusReady:      {model.OrderStatusCompleted},
	}

	order, err := s.orderRepo.GetByIDSimple(orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("order not found")
	}

	allowedTransitions := validTransitions[order.Status]
	if allowedTransitions == nil {
		return &ValidationError{
			Field:   "status",
			Message: "Cannot update status from: " + string(order.Status),
		}
	}

	isValid := false
	for _, s := range allowedTransitions {
		if s == newStatus {
			isValid = true
			break
		}
	}

	if !isValid {
		return &ValidationError{
			Field:   "status",
			Message: "Invalid status transition from " + string(order.Status) + " to " + string(newStatus),
		}
	}

	return s.orderRepo.UpdateStatus(orderID, newStatus)
}

// GetOrderStats 获取订单统计数据
func (s *OrderService) GetOrderStats() (map[string]interface{}, error) {
	today := time.Now().Format("2006-01-02")
	
	totalOrders, err := s.orderRepo.CountToday(today)
	if err != nil {
		return nil, err
	}

	pendingOrders, err := s.orderRepo.CountByStatus(model.OrderStatusPending)
	if err != nil {
		return nil, err
	}

	todayRevenue, err := s.orderRepo.GetTodayRevenue(today)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_orders_today": totalOrders,
		"pending_orders":     pendingOrders,
		"today_revenue":      todayRevenue,
	}, nil
}
