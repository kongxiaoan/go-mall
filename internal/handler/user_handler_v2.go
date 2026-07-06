package handler

import (
	"go-mall/internal/logger"
	"go-mall/internal/response"
	"go-mall/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// UserHandler 负责处理用户相关 HTTP 请求
// handler 层只处理 HTTP 参数、响应，不直接写业务细节
type UserHandlerV2 struct {
	userService *service.UserServiceV2
}

// NewUserHandler 创建用户 Handler
func NewUserHandlerV2(userService *service.UserServiceV2) *UserHandlerV2 {
	return &UserHandlerV2{
		userService: userService,
	}
}

// Register 用户注册接口
func (h *UserHandlerV2) Register(c *gin.Context) {
	var req service.RegisterRequest

	// ShouldBindJSON 会把请求体 JSON 绑定到结构体
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Warn("用户注册参数解析失败", zap.Error(err))
		response.Fail(c, 400, "请求参数格式错误")
		return
	}

	// 调用 service 执行业务逻辑
	user, err := h.userService.Register(req)
	if err != nil {
		logger.Log.Warn("用户注册失败",
			zap.String("username", req.Username),
			zap.Error(err),
		)
		response.Fail(c, 400, err.Error())
		return
	}

	logger.Log.Info("用户注册成功",
		zap.Int64("user_id", user.ID),
		zap.String("username", user.Username),
	)

	response.Success(c, user)
}

// Login 用户登录接口
func (h *UserHandlerV2) Login(c *gin.Context) {
	var req service.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Warn("用户登录参数解析失败", zap.Error(err))
		response.Fail(c, 400, "请求参数格式错误")
		return
	}

	loginResp, err := h.userService.Login(req)
	if err != nil {
		logger.Log.Warn("用户登录失败",
			zap.String("username", req.Username),
			zap.Error(err),
		)
		response.Fail(c, 400, err.Error())
		return
	}

	logger.Log.Info("用户登录成功",
		zap.String("username", req.Username),
	)

	response.Success(c, loginResp)
}

// Profile 查询当前登录用户信息
func (h *UserHandlerV2) Profile(c *gin.Context) {
	// user_id 是 JWT 中间件解析 token 后写入 gin.Context 的
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, 401, "未获取到登录用户")
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		response.Fail(c, 500, "用户 ID 类型错误")
		return
	}

	user, err := h.userService.GetProfile(userID)
	if err != nil {
		logger.Log.Warn("查询用户信息失败",
			zap.Int64("user_id", userID),
			zap.Error(err),
		)
		response.Fail(c, 404, err.Error())
		return
	}

	logger.Log.Info("查询用户信息成功",
		zap.Int64("user_id", user.ID),
		zap.String("username", user.Username),
	)

	response.Success(c, user)
}
