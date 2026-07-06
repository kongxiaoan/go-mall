package model

import "time"

// Product 表示商品模型
// Product 表示商品模型
// 当前版本开始接入 GORM，对应 MySQL 中的 products 表
type Product struct {
	ID          int64     `json:"id" gorm:"primaryKey;autoIncrement"` // 商品 ID，主键，自增
	Name        string    `json:"name" gorm:"size:128;not null"`      // 商品名称
	Description string    `json:"description" gorm:"size:255"`        // 商品描述
	PriceCent   int64     `json:"price_cent" gorm:"not null"`         // 商品价格，单位：分，避免 float64 精度问题
	Stock       int       `json:"stock" gorm:"not null"`              // 商品库存
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`   // 创建时间
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`   // 更新时间
}

// TableName 指定数据库表名
func (Product) TableName() string {
	return "products"
}
