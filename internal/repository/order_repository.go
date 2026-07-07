package repository

import (
	"errors"
	"go-mall/internal/model"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// DB 返回底层数据库对象
// service 层需要用它开启事务
func (r *OrderRepository) DB() *gorm.DB {
	return r.db
}

// CreateInTx 在事务中创建订单
func (r *OrderRepository) CreateInTx(tx *gorm.DB, order *model.Order) (*model.Order, error) {
	if err := tx.Create(order).Error; err != nil {
		return nil, err
	}

	return order, nil
}

// FindByIDAndUserID 根据订单 ID 和用户 ID 查询订单
// 加 user_id 条件是为了防止用户查询别人的订单
func (r *OrderRepository) FindByIDAndUserID(orderID int64, userID int64) (*model.Order, error) {
	var order model.Order

	err := r.db.Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("订单不存在")
		}

		return nil, err
	}

	return &order, nil
}

// FindByUserID 查询当前用户的订单列表
func (r *OrderRepository) FindByUserID(userID int64) ([]*model.Order, error) {
	var orders []*model.Order

	if err := r.db.Where("user_id = ?", userID).
		Order("id DESC").
		Find(&orders).Error; err != nil {
		return nil, err
	}

	return orders, nil
}
