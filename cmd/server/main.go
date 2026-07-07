package main

import (
	"go-mall/internal/config"
	"go-mall/internal/db"
	"go-mall/internal/logger"
	"go-mall/internal/router"

	"go.uber.org/zap"
)

func main() {
	// 加载项目配置
	// 当前版本开始从 configs/config.yaml 中读取
	cfg, err := config.LoadConfigV2()
	if err != nil {
		panic("配置加载失败：" + err.Error())
	}

	// 初始化日志
	if err := logger.InitLogger(cfg.Log); err != nil {
		panic("日志初始化失败：" + err.Error())
	}
	defer logger.Sync()

	logger.Log.Info("配置加载成功",
		zap.String("server_port", cfg.Server.Port),
		zap.String("mysql_host", cfg.MySQL.Host),
		zap.String("mysql_port", cfg.MySQL.Port),
		zap.String("log_level", cfg.Log.Level),
		zap.String("log_mode", cfg.Log.Mode),
	)

	// 初始化 MySQL 数据库连接
	database, err := db.NewMySQL(cfg.MySQL)
	if err != nil {
		logger.Log.Fatal("MySQL 初始化失败", zap.Error(err))
	}

	redisClient, err := db.NewRedis(cfg.Redis)
	if err != nil {
		logger.Log.Fatal("Redis init failed", zap.Error(err))
	}

	// 创建 Gin 路由
	r := router.NewRouter(database, redisClient, cfg)

	logger.Log.Info("go-mall 服务启动成功",
		zap.String("port", cfg.Server.Port),
	)

	// 启动 HTTP 服务
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		logger.Log.Fatal("HTTP 服务启动失败", zap.Error(err))
	}
}
