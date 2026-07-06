package handler

import (
	"go-mall/internal/logger"
	"go-mall/internal/response"
	"go-mall/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// UserHandler 负责处理用户相关 HTTP 请求
// handler 层只处理 HTTP 参数、响应，不直接写业务细节
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler 创建用户 Handler
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// Register 用户注册接口
func (h *UserHandler) Register(c *gin.Context) {
	var req service.RegisterRequest

	// ShouldBindJSON 会把请求体 JSON 绑定到结构体
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Warn("user_register_bind_failed",
			zap.String("api_version", "v1"),
			zap.Error(err),
		)
		response.Fail(c, 400, "请求参数格式错误")
		return
	}

	// 调用 service 执行业务逻辑
	user, err := h.userService.Register(req)
	if err != nil {
		logger.Log.Warn("user_register_failed",
			zap.String("api_version", "v1"),
			zap.String("username", req.Username),
			zap.Error(err),
		)
		response.Fail(c, 400, err.Error())
		return
	}
	logger.Log.Info("user_register_succeeded",
		zap.String("api_version", "v1"),
		zap.Int64("user_id", user.ID),
		zap.String("username", user.Username),
	)
	response.Success(c, user)
}

// Login 用户登录接口
func (h *UserHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Warn("user_login_bind_failed",
			zap.String("api_version", "v1"),
			zap.Error(err),
		)
		response.Fail(c, 400, "请求参数格式错误")
		return
	}

	user, err := h.userService.Login(req)
	if err != nil {
		logger.Log.Warn("user_login_failed",
			zap.String("api_version", "v1"),
			zap.String("username", req.Username),
			zap.Error(err),
		)
		response.Fail(c, 400, err.Error())
		return
	}

	logger.Log.Info("user_login_succeeded",
		zap.String("api_version", "v1"),
		zap.Int64("user_id", user.ID),
		zap.String("username", user.Username),
	)
	response.Success(c, user)
}

// Profile 查询用户信息接口
func (h *UserHandler) Profile(c *gin.Context) {
	// 获取路径参数 id
	// 例如 /api/users/profile/1 中的 1
	idStr := c.Param("id")

	// 把字符串 id 转成 int64
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		logger.Log.Warn("user_profile_invalid_id",
			zap.String("api_version", "v1"),
			zap.String("id", idStr),
			zap.Error(err),
		)
		response.Fail(c, 400, "用户 ID 格式错误")
		return
	}

	user, err := h.userService.GetProfile(id)
	if err != nil {
		logger.Log.Warn("user_profile_failed",
			zap.String("api_version", "v1"),
			zap.Int64("user_id", id),
			zap.Error(err),
		)
		response.Fail(c, 404, err.Error())
		return
	}

	logger.Log.Info("user_profile_succeeded",
		zap.String("api_version", "v1"),
		zap.Int64("user_id", user.ID),
		zap.String("username", user.Username),
	)
	response.Success(c, user)
}

func (h *UserHandler) GetAll(c *gin.Context) {
	users, err := h.userService.GetAll()
	if err != nil {
		logger.Log.Error("user_list_failed",
			zap.String("api_version", "v1"),
			zap.Error(err),
		)
		response.Fail(c, 503, err.Error())
		return
	}

	logger.Log.Info("user_list_succeeded",
		zap.String("api_version", "v1"),
		zap.Int("user_count", len(users)),
	)
	response.Success(c, users)
}
