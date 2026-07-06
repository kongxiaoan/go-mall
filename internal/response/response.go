package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 是项目统一的接口返回结构
// 以后所有接口都尽量返回这个格式，方便前端统一处理
type Response struct {
	Code    int         `json:"code"`    // 业务状态码，0 表示成功，非 0 表示失败
	Message string      `json:"message"` // 提示信息
	Data    interface{} `json:"data"`    // 具体返回数据，可以是字符串、对象、数组等
}

// Success 返回成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    data,
	})
}

// Fail 返回失败响应
func Fail(c *gin.Context, code int, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"code":    code,
		"message": "fail",
		"data":    data,
	})
}
