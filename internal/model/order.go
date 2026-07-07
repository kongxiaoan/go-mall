package model

import "time"

const (
	OrderStatusPending = "PENDING" // 待支付
	OrderStatusPaid    = "PAID"    // 已支付
	OrderStatusClose   = "CLOSE"   // 已关闭
)

// Order 表示订单模型
// 当前版本订单只包含一个商品，后续可以扩展成 order_items 订单明细表
type Order struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`      // 订单 ID
	OrderNo   string    `json:"order_no" gorm:"size:64;not null;unique"` // 订单编号
	UserID    int64     `json:"user_id" gorm:"not null;index"`           // 用户 ID
	ProductID int64     `json:"product_id" gorm:"not null;index"`        // 商品 ID
	Quantity  int       `json:"quantity" gorm:"not null"`                // 购买数量
	PriceCent int64     `json:"price_cent" gorm:"not null"`              // 下单时商品单价，单位：分
	TotalCent int64     `json:"total_cent" gorm:"not null"`              // 订单总金额，单位：分
	Status    string    `json:"status" gorm:"size:32;not null;index"`    // 订单状态
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`        // 创建时间
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`        // 更新时间
}

// TableName 指定数据库表名
func (Order) TableName() string {
	return "orders"
}
