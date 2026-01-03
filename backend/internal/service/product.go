package service

import (
	"errors"
	"sushi-backend/internal/model"
	"sushi-backend/internal/repository"
)

// ProductService 产品服务
type ProductService struct {
	productRepo *repository.ProductRepository
}

// NewProductService 创建产品服务
func NewProductService(productRepo *repository.ProductRepository) *ProductService {
	return &ProductService{
		productRepo: productRepo,
	}
}

// GetAllProducts 获取所有产品
func (s *ProductService) GetAllProducts(category string, search string) ([]model.Product, error) {
	return s.productRepo.GetAll(category, search)
}

// GetProductByID 获取产品详情
func (s *ProductService) GetProductByID(id int) (*model.Product, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, errors.New("product not found")
	}
	return product, nil
}

// GetProductsByCategory 获取分类下的产品
func (s *ProductService) GetProductsByCategory(category string) ([]model.Product, error) {
	return s.productRepo.GetByCategory(category)
}

// GetFeaturedProducts 获取推荐产品
func (s *ProductService) GetFeaturedProducts(limit int) ([]model.Product, error) {
	return s.productRepo.GetFeatured(limit)
}

// UpdateProductStock 更新产品库存
func (s *ProductService) UpdateProductStock(productID int, quantity int) error {
	return s.productRepo.UpdateStock(productID, quantity)
}

// CreateProduct 创建产品
func (s *ProductService) CreateProduct(product *model.Product) error {
	return s.productRepo.Create(product)
}

// UpdateProduct 更新产品
func (s *ProductService) UpdateProduct(product *model.Product) error {
	return s.productRepo.Update(product)
}

// DeleteProduct 删除产品
func (s *ProductService) DeleteProduct(id int) error {
	return s.productRepo.Delete(id)
}

// GetProductStats 获取产品统计
func (s *ProductService) GetProductStats() (map[string]interface{}, error) {
	totalProducts, err := s.productRepo.Count()
	if err != nil {
		return nil, err
	}

	categories, err := s.productRepo.GetCategories()
	if err != nil {
		return nil, err
	}

	lowStock, err := s.productRepo.GetLowStockProducts(10)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_products": totalProducts,
		"categories":     len(categories),
		"low_stock":      len(lowStock),
	}, nil
}
