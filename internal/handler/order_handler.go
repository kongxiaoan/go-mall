package handler

import (
	"go-mall/internal/logger"
	"go-mall/internal/response"
	"go-mall/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// OrderHandler 负责处理订单相关 HTTP 请求
type OrderHandler struct {
	orderService *service.OrderService
}

// NewOrderHandler 创建订单 Handler
func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

// Create 创建订单接口
func (h *OrderHandler) Create(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Fail(c, 401, "未登录")
		return
	}

	var req service.CreateOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Warn("创建订单参数解析失败", zap.Error(err))
		response.Fail(c, 400, "请求参数格式错误")
		return
	}

	order, err := h.orderService.CreateOrder(userID, req)
	if err != nil {
		logger.Log.Warn("创建订单失败",
			zap.Int64("user_id", userID),
			zap.Int64("product_id", req.ProductID),
			zap.Int("quantity", req.Quantity),
			zap.Error(err),
		)
		response.Fail(c, 400, err.Error())
		return
	}

	response.Success(c, order)
}

// List 查询当前用户订单列表
func (h *OrderHandler) List(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Fail(c, 401, "未登录")
		return
	}

	orders, err := h.orderService.ListOrders(userID)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}

	response.Success(c, orders)
}

// Detail 查询订单详情
func (h *OrderHandler) Detail(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Fail(c, 401, "未登录")
		return
	}

	idStr := c.Param("id")

	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Fail(c, 400, "订单 ID 格式错误")
		return
	}

	order, err := h.orderService.GetOrderDetail(userID, orderID)
	if err != nil {
		response.Fail(c, 404, err.Error())
		return
	}

	response.Success(c, order)
}

// getUserIDFromContext 从 gin.Context 中获取当前登录用户 ID
// user_id 是 JWT 中间件解析 token 后写进去的
func getUserIDFromContext(c *gin.Context) (int64, bool) {
	value, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	userID, ok := value.(int64)
	if !ok {
		return 0, false
	}

	return userID, true
}
