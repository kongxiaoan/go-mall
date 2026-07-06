package repository

import (
	"errors"
	"go-mall/internal/logger"
	"go-mall/internal/model"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// UserRepository 负责用户数据的存取
// 当前版本开始使用 GORM 操作 MySQL
type UserRepositoryV2 struct {
	db *gorm.DB // GORM 数据库连接对象
}

// NewUserRepository 创建用户仓储对象
func NewUserRepositoryV2(db *gorm.DB) *UserRepositoryV2 {
	return &UserRepositoryV2{
		db: db,
	}
}

// Create 创建用户
func (r *UserRepositoryV2) Create(user *model.User) (*model.User, error) {
	// 判断用户名是否已存在
	var count int64
	if err := r.db.Model(&model.User{}).
		Where("username = ?", user.Username).
		Count(&count).Error; err != nil {
		logger.Log.Error("user_create_count_failed",
			zap.String("username", user.Username),
			zap.Error(err),
		)
		return nil, err
	}

	if count > 0 {
		return nil, errors.New("用户名已存在")
	}

	// 写入数据库
	if err := r.db.Create(user).Error; err != nil {
		logger.Log.Error("user_create_insert_failed",
			zap.String("username", user.Username),
			zap.Error(err),
		)
		return nil, err
	}

	return user, nil
}

// FindByUsername 根据用户名查询用户
func (r *UserRepositoryV2) FindByUsername(username string) (*model.User, error) {
	var user model.User

	// 查询 username 等于指定值的第一条记录
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		// 如果记录不存在，统一转成业务错误
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}

		// 其他错误直接返回，例如数据库连接异常
		logger.Log.Error("user_find_by_username_failed",
			zap.String("username", username),
			zap.Error(err),
		)
		return nil, err
	}

	return &user, nil
}

// FindByID 根据用户 ID 查询用户
func (r *UserRepositoryV2) FindByID(id int64) (*model.User, error) {
	var user model.User

	err := r.db.First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}

		logger.Log.Error("user_find_by_id_failed",
			zap.Int64("user_id", id),
			zap.Error(err),
		)
		return nil, err
	}

	return &user, nil
}
