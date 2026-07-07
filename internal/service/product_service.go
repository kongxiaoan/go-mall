package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go-mall/internal/logger"
	"go-mall/internal/model"
	"go-mall/internal/repository"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// ProductService 负责商品业务逻辑
// 当前商品逻辑比较简单，但仍然保留 service 层
// 后面会在这里加入商品状态、库存校验、缓存逻辑等
type ProductService struct {
	productRepo *repository.ProductRepository
	redis       *redis.Client
}

// NewProductService 创建商品业务对象
func NewProductService(productRepo *repository.ProductRepository, redisClient *redis.Client) *ProductService {
	return &ProductService{
		productRepo: productRepo,
		redis:       redisClient,
	}
}

// ListProducts 查询商品列表
func (s *ProductService) ListProducts() ([]*model.Product, error) {
	return s.productRepo.FindAll()
}

// GetProductDetail 查询商品详情
// 查询流程：
// 1. 先查 Redis
// 2. Redis 命中：直接返回
// 3. Redis 未命中：查 MySQL
// 4. MySQL 查到后：写入 Redis
// 5. 返回商品
func (s *ProductService) GetProductDetail(id int64) (*model.Product, error) {
	if id <= 0 {
		return nil, errors.New("商品 ID 不合法")
	}

	ctx := context.Background()
	cacheKey := buildProductCacheKey(id)

	// 1. 先查redis
	cacheValue, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var product model.Product
		// Redis 里存的是 JSON 字符串，需要反序列化成 Product
		if err := json.Unmarshal([]byte(cacheValue), &product); err == nil {
			logger.Log.Info("商品详情缓存命中",
				zap.Int64("product_id", id),
				zap.String("cache_key", cacheKey),
			)
			return &product, nil
		}

		// 如果反序列化失败，说明缓存数据可能脏了
		// 这里不直接报错，而是删除缓存后继续查 MySQL
		logger.Log.Warn("商品详情缓存反序列化失败，删除缓存后查询 MySQL",
			zap.Int64("product_id", id),
			zap.String("cache_key", cacheKey),
			zap.Error(err),
		)
		_ = s.redis.Del(ctx, cacheKey).Err()
	} else if !errors.Is(err, redis.Nil) {
		// err 不是 redis.Nil，说明 Redis 本身出问题了
		// 缓存异常不应该直接导致商品详情不可用，所以降级查 MySQL
		logger.Log.Warn("查询 Redis 失败，降级查询 MySQL",
			zap.Int64("product_id", id),
			zap.String("cache_key", cacheKey),
			zap.Error(err),
		)
	} else {
		// redis.Nil 表示 key 不存在，也就是缓存未命中
		logger.Log.Info("商品详情缓存未命中",
			zap.Int64("product_id", id),
			zap.String("cache_key", cacheKey),
		)
	}

	// 2. Redis 未命中或异常，查询 MySQL
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// 3. MySQL 查到后，写入 Redis
	productBytes, err := json.Marshal(product)
	if err != nil {
		// 序列化失败不影响主流程，记录日志后直接返回 MySQL 数据
		logger.Log.Warn("商品详情序列化失败，跳过写入 Redis",
			zap.Int64("product_id", id),
			zap.Error(err),
		)
		return product, nil
	}

	// 设置缓存过期时间
	// 当前设置 10 分钟，后续可改成配置项
	if err := s.redis.Set(ctx, cacheKey, string(productBytes), 10*time.Minute).Err(); err != nil {
		// 写缓存失败不影响主流程
		logger.Log.Warn("商品详情写入 Redis 失败",
			zap.Int64("product_id", id),
			zap.String("cache_key", cacheKey),
			zap.Error(err),
		)
		return product, nil
	}

	logger.Log.Info("商品详情写入 Redis 成功",
		zap.Int64("product_id", id),
		zap.String("cache_key", cacheKey),
	)

	return product, nil
}

func buildProductCacheKey(id int64) string {
	return fmt.Sprintf("go_mall:product:%d", id)
}
