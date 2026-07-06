package service

import (
	"errors"
	"go-mall/internal/model"
	"go-mall/internal/repository"
)

// ProductService 负责商品业务逻辑
// 当前商品逻辑比较简单，但仍然保留 service 层
// 后面会在这里加入商品状态、库存校验、缓存逻辑等
type ProductService struct {
	productRepo *repository.ProductRepository
}

// NewProductService 创建商品业务对象
func NewProductService(productRepo *repository.ProductRepository) *ProductService {
	return &ProductService{
		productRepo: productRepo,
	}
}

// ListProducts 查询商品列表
func (s *ProductService) ListProducts() ([]*model.Product, error) {
	return s.productRepo.FindAll()
}

// GetProductDetail 查询商品详情
func (s *ProductService) GetProductDetail(id int64) (*model.Product, error) {
	if id <= 0 {
		return nil, errors.New("商品 ID 不合法")
	}

	return s.productRepo.FindByID(id)
}
