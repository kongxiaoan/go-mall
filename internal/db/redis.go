package db

import (
	"context"
	"go-mall/internal/config"
	"go-mall/internal/logger"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func NewRedis(cfg config.RedisConfig) (*redis.Client, error) {
	// 创建redis 客户端
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Ping 一下 Redis，确认连接可用
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Log.Error("Redis 连接失败",
			zap.String("addr", cfg.Addr),
			zap.Error(err),
		)
		return nil, err
	}

	logger.Log.Info("Redis 连接成功",
		zap.String("addr", cfg.Addr),
		zap.Int("db", cfg.DB),
	)
	return rdb, nil
}
