package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go-mall/internal/cache"
	"go-mall/internal/logger"
	"go-mall/internal/model"
	"go-mall/internal/repository"
	"math/rand"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// 空值缓存 防穿透核心
const emptyProductCache = "null"

const (
	// 正常商品缓存使用“基础 TTL + 随机抖动”，避免大量商品在同一秒集中失效造成缓存雪崩。
	productDetailBaseTTL      = 10 * time.Minute
	productDetailMaxJitterTTL = 5 * time.Minute

	// 空值缓存也要设置较短 TTL：既能拦截短时间内反复查询不存在商品的请求，又避免商品后续补录后长时间不可见。
	emptyProductBaseTTL      = 2 * time.Minute
	emptyProductMaxJitterTTL = 1 * time.Minute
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
	// 现在是直接插数据库的
	return s.productRepo.FindAll()
}

// GetProductDetail 查询商品详情
// 查询流程：
// 1. 先查 Redis
// 2. Redis 命中：直接返回
// 3. Redis 命中空值：直接返回商品不存在
// 4. Redis 未命中：查 MySQL
// 5. MySQL 查到后写入 Redis
// 6. MySQL 查不到则写入空值缓存
func (s *ProductService) GetProductDetail(id int64) (*model.Product, error) {
	if id <= 0 {
		return nil, errors.New("商品 ID 不合法")
	}

	ctx := context.Background()
	cacheKey := buildProductCacheKey(id)

	// 1. 先查redis
	cacheValue, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		if cacheValue == cache.EmptyProductCacheValue {
			// 空值缓存命中 防止穿透
			return nil, errors.New("商品不存在")
		}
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
	}

	// 2. Redis 未命中或异常，查询 MySQL
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		//  MySQL 也没有 -> 写空值存储
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 缓存空对象是防缓存穿透的关键：同一个不存在的商品 ID 在短 TTL 内不会反复打到 MySQL。
			_ = s.redis.Set(ctx, cacheKey, cache.EmptyProductCacheValue, emptyProductCacheTTL()).Err()
			return nil, errors.New("商品不存在")
		}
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
	// 当前使用 10~15 分钟随机 TTL，后续可改成配置项。
	ttl := cache.ProductDetailTTL()
	if err := s.redis.Set(ctx, cacheKey, string(productBytes), ttl).Err(); err != nil {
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

// Redis Key 统一规范
func buildProductCacheKey(id int64) string {
	return fmt.Sprintf("go_mall:product:detail%d", id)
}

func productDetailCacheTTL() time.Duration {
	return productDetailBaseTTL + randomTTLJitter(productDetailMaxJitterTTL)
}

func emptyProductCacheTTL() time.Duration {
	return emptyProductBaseTTL + randomTTLJitter(emptyProductMaxJitterTTL)
}

func randomTTLJitter(max time.Duration) time.Duration {
	if max <= 0 {
		return 0
	}

	// 使用纳秒级随机值，避免把“5 分钟抖动”误写成毫秒级抖动，导致雪崩风险仍然存在。
	return time.Duration(rand.Int63n(int64(max)))
}
