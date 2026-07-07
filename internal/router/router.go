package router

import (
	"go-mall/internal/auth"
	"go-mall/internal/config"
	"go-mall/internal/handler"
	"go-mall/internal/middleware"
	"go-mall/internal/repository"
	"go-mall/internal/response"
	"go-mall/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// NewRouter 创建并返回 Gin 路由引擎
// db 是 MySQL 数据库连接，用来初始化需要数据库的模块
func NewRouter(db *gorm.DB,
	redisClient *redis.Client,
	cfg *config.ConfigV2) *gin.Engine {
	// gin.Default() 默认带 Logger 和 Recovery 中间件
	r := gin.Default()

	// 健康检查接口
	r.GET("/ping", func(c *gin.Context) {
		response.Success(c, "pong")
	})

	// 初始化 JWT 管理器
	jwtManager := auth.NewManager(cfg.JWT)

	// =========================
	// 初始化用户模块依赖
	// 依赖关系：
	// MySQL -> repository -> JWT Manager -> service -> handler
	// =========================
	userRepo := repository.NewUserRepositoryV2(db)
	userService := service.NewUserServiceV2(userRepo, jwtManager)
	userHandler := handler.NewUserHandlerV2(userService)

	// =========================
	// 初始化商品模块依赖
	// 当前版本商品模块已经从内存 map 改为 MySQL
	// 依赖关系：
	// MySQL -> repository -> service -> handler
	// =========================
	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo, redisClient)
	productHandler := handler.NewProductHandler(productService)

	// 创建 /api 路由组
	api := r.Group("/api")

	// 用户模块路由
	users := api.Group("/users")
	{
		// 用户注册：不需要登录
		users.POST("/register", userHandler.Register)

		// 用户登录：不需要登录
		users.POST("/login", userHandler.Login)

		// 查询当前用户信息：需要登录
		users.GET("/profile", middleware.AuthMiddleware(jwtManager), userHandler.Profile)
	}

	// 商品模块路由
	products := api.Group("/products")
	{
		// 查询商品列表
		products.GET("", productHandler.List)

		// 查询商品详情
		products.GET("/:id", productHandler.Detail)
	}

	return r
}
