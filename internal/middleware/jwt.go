package middleware

import (
	"go-mall/internal/auth"
	"go-mall/internal/logger"
	"go-mall/internal/response"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuthMiddleware 创建 JWT 鉴权中间件
// 中间件会在进入业务 handler 之前执行
func AuthMiddleware(jwtManager *auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			response.Fail(c, 401, "缺少Authorization 请求头")
			c.Abort()
			return
		}
		// Authorization 标准格式：
		// Bearer <token>
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Fail(c, 401, "Authorization 格式错误")
			c.Abort()
			return
		}

		tokenString := strings.TrimSpace(parts[1])
		if tokenString == "" {
			response.Fail(c, 401, "token 不能为空")
			c.Abort()
			return
		}

		// 解析 token
		claims, err := jwtManager.ParseToken(tokenString)
		if err != nil {
			logger.Log.Warn("JWT 解析失败", zap.Error(err))
			response.Fail(c, 401, "token 无效或已过期")
			c.Abort()
			return
		}

		// 把用户信息放入 gin.Context
		// 后面的 handler 可以通过 c.GetInt64("user_id") 获取当前用户 ID
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)

		// 放行，继续执行后续 handler
		c.Next()
	}
}
