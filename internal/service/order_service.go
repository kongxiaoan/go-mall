package service

import (
	"context"
	"errors"
	"fmt"
	"go-mall/internal/cache"
	"go-mall/internal/logger"
	"go-mall/internal/model"
	"go-mall/internal/repository"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// OrderService 负责订单业务逻辑
type OrderService struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
	redis       *redis.Client
}

// NewOrderService 创建订单业务对象
func NewOrderService(
	orderRepo *repository.OrderRepository,
	productRepo *repository.ProductRepository,
	redisClient *redis.Client,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		redis:       redisClient,
	}
}

// CreateOrderRequest 创建订单请求参数
type CreateOrderRequest struct {
	ProductID int64 `json:"product_id"` // 商品 ID
	Quantity  int   `json:"quantity"`   // 购买数量
}

// CreateOrder 创建订单
// 当前版本是同步创建订单：查商品、扣库存、写订单都在一个 MySQL 事务中完成
func (s *OrderService) CreateOrder(userID int64, req CreateOrderRequest) (*model.Order, error) {
	if userID <= 0 {
		return nil, errors.New("用户未登录")
	}

	if req.ProductID <= 0 {
		return nil, errors.New("商品 ID 不合法")
	}

	if req.Quantity <= 0 {
		return nil, errors.New("购买数量必须大于 0")
	}

	// 简单防御：避免单次购买数量过大
	if req.Quantity > 100 {
		return nil, errors.New("单次购买数量不能超过 100")
	}
	// 开启事务
	tx := s.orderRepo.DB().Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// 确保出现 panic 时回滚事务
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// 1. 查询商品并加行锁
	// SELECT ... FOR UPDATE
	// 当前事务提交前，其他事务不能同时修改这行商品库存
	product, err := s.productRepo.FindByIDForUpdate(tx, req.ProductID)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	// 2. 检查库存
	if product.Stock < req.Quantity {
		tx.Rollback()
		return nil, errors.New("商品库存不足")
	}

	// 3. 扣减库存
	newStock := product.Stock - req.Quantity
	if err := s.productRepo.UpdateStockInTx(tx, product.ID, newStock); err != nil {
		tx.Rollback()
		return nil, err
	}

	// 4. 创建订单
	order := &model.Order{
		OrderNo:   generateOrderNo(userID),
		UserID:    userID,
		ProductID: product.ID,
		Quantity:  req.Quantity,
		PriceCent: product.PriceCent,
		TotalCent: product.PriceCent * int64(req.Quantity),
		Status:    model.OrderStatusPending,
	}

	order, err = s.orderRepo.CreateInTx(tx, order)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	// 5. 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// 6. 删除商品详情缓存
	// 注意：必须在事务提交成功后删除缓存
	// 如果事务失败，不应该删除缓存
	s.deleteProductCache(product.ID)

	logger.Log.Info("创建订单成功",
		zap.Int64("order_id", order.ID),
		zap.String("order_no", order.OrderNo),
		zap.Int64("user_id", userID),
		zap.Int64("product_id", product.ID),
		zap.Int("quantity", req.Quantity),
		zap.Int("new_stock", newStock),
	)

	return order, nil
}

// ListOrders 查询当前用户订单列表
func (s *OrderService) ListOrders(userID int64) ([]*model.Order, error) {
	if userID <= 0 {
		return nil, errors.New("用户未登录")
	}

	return s.orderRepo.FindByUserID(userID)
}

// GetOrderDetail 查询当前用户订单详情
func (s *OrderService) GetOrderDetail(userID int64, orderID int64) (*model.Order, error) {
	if userID <= 0 {
		return nil, errors.New("用户未登录")
	}

	if orderID <= 0 {
		return nil, errors.New("订单 ID 不合法")
	}

	return s.orderRepo.FindByIDAndUserID(orderID, userID)
}

func (s *OrderService) deleteProductCache(productID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cacheKey := cache.ProductDetailKey(productID)

	if err := s.redis.Del(ctx, cacheKey).Err(); err != nil {
		logger.Log.Warn("创建订单后删除商品缓存失败",
			zap.Int64("product_id", productID),
			zap.String("cache_key", cacheKey),
			zap.Error(err),
		)
		return
	}

	logger.Log.Info("创建订单后删除商品缓存成功",
		zap.Int64("product_id", productID),
		zap.String("cache_key", cacheKey),
	)
}

// generateOrderNo 生成订单编号
// 当前版本用时间戳 + 用户 ID 简单生成，后续可以改为雪花算法或号段服务
func generateOrderNo(userID int64) string {
	return fmt.Sprintf("ORD%d%d", time.Now().UnixNano(), userID)
}
