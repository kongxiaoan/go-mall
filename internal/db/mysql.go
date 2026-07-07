package db

import (
	"fmt"
	"go-mall/internal/config"
	"go-mall/internal/logger"
	"go-mall/internal/model"
	"go-mall/internal/repository"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NewMySQL 创建 MySQL 数据库连接
func NewMySQL(cfg config.MySQLConfig) (*gorm.DB, error) {
	// 拼接 MySQL DSN
	// DSN 全称 Data Source Name，用来描述数据库连接信息
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Charset,
	)

	logger.Log.Info("开始连接 MySQL",
		zap.String("host", cfg.Host),
		zap.String("port", cfg.Port),
		zap.String("database", cfg.Database),
	)

	// 打开数据库连接
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Log.Error("MySQL 连接失败", zap.Error(err))
		return nil, err
	}

	logger.Log.Info("MySQL 连接成功")

	// 自动迁移数据库表
	// 当前版本迁移 users 和 products 两张表
	if err := database.AutoMigrate(
		&model.User{},
		&model.Product{},
		&model.Order{},
	); err != nil {
		logger.Log.Error("数据库表自动迁移失败", zap.Error(err))
		return nil, err
	}

	logger.Log.Info("数据库表自动迁移完成",
		zap.Strings("tables", []string{"users", "products", "orders"}),
	)

	// 初始化商品数据
	if err := initProductData(database); err != nil {
		logger.Log.Error("初始化商品数据失败", zap.Error(err))
		return nil, err
	}

	return database, nil
}

// initProductData 初始化商品数据
// 只在 products 表为空时插入模拟商品，避免每次启动都重复插入
func initProductData(database *gorm.DB) error {
	productRepo := repository.NewProductRepository(database)

	count, err := productRepo.Count()
	if err != nil {
		return err
	}

	if count > 0 {
		logger.Log.Info("products 表已有数据，跳过初始化",
			zap.Int64("count", count),
		)
		return nil
	}

	products := []*model.Product{
		{
			Name:        "Go 语言实战课程",
			Description: "适合初学者的 Go 后端项目实战课程",
			PriceCent:   9900,
			Stock:       100,
		},
		{
			Name:        "微服务架构入门",
			Description: "从单体服务到微服务拆分的完整学习资料",
			PriceCent:   12900,
			Stock:       50,
		},
		{
			Name:        "Redis 缓存实战",
			Description: "讲解 Redis 缓存、分布式锁、缓存击穿等场景",
			PriceCent:   7900,
			Stock:       80,
		},
	}

	if err := productRepo.CreateBatch(products); err != nil {
		return err
	}

	logger.Log.Info("初始化商品数据完成",
		zap.Int("count", len(products)),
	)

	return nil
}
