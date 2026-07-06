package handler

import (
	"go-mall/internal/logger"
	"go-mall/internal/response"
	"go-mall/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ProductHandler 负责处理商品相关 HTTP 请求
// handler 层只负责参数解析和响应返回
type ProductHandler struct {
	productService *service.ProductService
}

// NewProductHandler 创建商品 Handler
func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

// List 商品列表接口
func (h *ProductHandler) List(c *gin.Context) {
	products, err := h.productService.ListProducts()
	if err != nil {
		logger.Log.Error("product_list_failed", zap.Error(err))
		response.Fail(c, 500, err.Error())
		return
	}

	logger.Log.Info("product_list_succeeded", zap.Int("product_count", len(products)))
	response.Success(c, products)
}

// Detail 商品详情接口
func (h *ProductHandler) Detail(c *gin.Context) {
	// 获取路径参数 id
	// 例如：/api/products/1 中的 1
	idStr := c.Param("id")

	// 将字符串 ID 转成 int64
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		logger.Log.Warn("product_detail_invalid_id",
			zap.String("id", idStr),
			zap.Error(err),
		)
		response.Fail(c, 400, "商品 ID 格式错误")
		return
	}

	product, err := h.productService.GetProductDetail(id)
	if err != nil {
		logger.Log.Warn("product_detail_failed",
			zap.Int64("product_id", id),
			zap.Error(err),
		)
		response.Fail(c, 404, err.Error())
		return
	}

	logger.Log.Info("product_detail_succeeded", zap.Int64("product_id", product.ID))
	response.Success(c, product)
}
