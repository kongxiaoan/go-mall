package cache

import (
	"fmt"
	"math/rand"
	"time"
)

// EmptyProductCacheValue 表示商品不存在时写入 Redis 的空值
// 用于防止缓存穿透
const EmptyProductCacheValue = "null"

// ProductDetailKey 构建商品详情缓存 key
// 统一格式：go_mall:product:detail:{id}
func ProductDetailKey(productID int64) string {
	return fmt.Sprintf("go_mall:product:detail:%d", productID)
}

// ProductDetailTTL 返回商品详情缓存过期时间
// 基础 10 分钟 + 0~5 分钟随机值
// 作用：避免大量 key 同一时间过期导致缓存雪崩
func ProductDetailTTL() time.Duration {
	return 10*time.Minute + time.Duration(rand.Intn(300))*time.Second
}

// EmptyProductTTL 返回空值缓存过期时间
// 空值缓存不应该太久，否则新商品刚创建后可能短时间查不到
func EmptyProductTTL() time.Duration {
	return 2 * time.Minute
}
