package router

//
//import (
//	"go-mall/internal/auth"
//	"go-mall/internal/config"
//	"go-mall/internal/handler"
//	"go-mall/internal/logger"
//	"go-mall/internal/middleware"
//	"go-mall/internal/repository"
//	"go-mall/internal/response"
//	"go-mall/internal/service"
//
//	"github.com/gin-gonic/gin"
//	"gorm.io/gorm"
//)
//
//// NewRouter 创建并返回 Gin 路由引擎
//// 以后所有接口路由都会集中注册在这里
//// gin.Engine整个 Web 服务的核心对象
//// 1. 注册路由
//// 2. 接收 HTTP 请求
//// 3. 匹配对应接口
//// 4. 执行 handler
//// 5. 返回响应
//func NewRouter(db *gorm.DB, cfg *config.ConfigV2) *gin.Engine {
//	// gin.New() 是干净的路由引擎，不会自动挂 Gin 默认 Logger / Recovery。
//	// 这里显式使用项目自己的 zap 中间件，保证日志格式统一。
//	r := gin.New()
//	r.Use(logger.GinLogger(), logger.GinRecovery())
//	// default 默认带两个中间件：new 是干净的
//	// 什么是中间件 :中间件是在请求到达业务 handler 前后执行的一段逻辑。
//	//r1 := gin.New()
//	// 健康检查接口
//	// 用于确认服务是否正常启动
//	// 注册路由
//	r.GET("/ping", func(c *gin.Context) {
//		//handle 处理一次具体的 HTTP 请求handlers ...HandlerFunc
//		//1. 获取请求参数
//		//2. 获取请求头
//		//3. 获取 JSON body
//		//4. 返回 JSON
//		//5. 设置上下文数据
//		//6. 中断请求
//		response.Success(c, "pong")
//	})
//
//	// 初始化 JWT 管理器
//	jwtManager := auth.NewManager(cfg.JWT)
//
//	// =========================
//	// 初始化用户模块依赖
//	// 当前版本先手动组装依赖：
//	// repository -> service -> handler
//	// 后面引入 wire 后，这部分会自动生成
//	// =========================
//	//服务启动后，内存 map 会一直存在 服务重启后，内存 map 清空 这里初始化UserRepo
//	userRepo := repository.NewUserRepository()
//	userService := service.NewUserService(userRepo)
//	userHandler := handler.NewUserHandler(userService)
//
//	// =========================
//	// 初始化商品模块依赖
//	// 商品模块和用户模块一样，也采用三层结构
//	// =========================
//	productRepo := repository.NewProductRepository()
//	productService := service.NewProductService(productRepo)
//	productHandler := handler.NewProductHandler(productService)
//
//	// =========================
//	// 初始化用户模块依赖
//	// 当前版本用户模块已经从内存 map 改为 MySQL
//	// 依赖关系：
//	// MySQL -> repository -> service -> handler
//	// =========================
//	userRepoV2 := repository.NewUserRepositoryV2(db)
//	userServiceV2 := service.NewUserServiceV2(userRepoV2, jwtManager)
//	userHandlerV2 := handler.NewUserHandlerV2(userServiceV2)
//	// 创建 /api 路由组
//	api := r.Group("/api")
//
//	users := api.Group("/users")
//	{
//		users.POST("/register", userHandler.Register)
//		users.POST("/login", userHandler.Login)
//		users.GET("/profile/:id", middleware.AuthMiddleware(jwtManager), userHandler.Profile)
//		users.GET("/getAll", middleware.AuthMiddleware(jwtManager), userHandler.GetAll)
//	}
//
//	usersV2 := api.Group("/users/v2")
//	{
//		usersV2.POST("/register", userHandlerV2.Register)
//		usersV2.POST("/login", userHandlerV2.Login)
//		usersV2.GET("/profile/:id", middleware.AuthMiddleware(jwtManager), userHandlerV2.Profile)
//	}
//
//	// 商品模块路由
//	products := api.Group("/products")
//	{
//		// 查询商品列表
//		products.GET("", middleware.AuthMiddleware(jwtManager), productHandler.List)
//		// 查询商品详情
//		products.GET("/:id", middleware.AuthMiddleware(jwtManager), productHandler.Detail)
//	}
//	return r
//}
