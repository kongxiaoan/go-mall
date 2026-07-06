package repository

import (
	"errors"
	"fmt"
	"go-mall/internal/model"
	"sync"
)

// UserRepository 负责用户数据的存取
// 当前版本用内存 map 模拟数据库
// 后面接 MySQL 后，这一层会改成 GORM 操作数据库
type UserRepository struct {
	mu       sync.RWMutex           // 读写锁，防止并发读写 map 出问题
	users    map[int64]*model.User  // 用用户 ID 存用户
	username map[string]*model.User // 用用户名查用户
	nextID   int64                  // 自增 ID
}

// NewUserRepository 创建用户仓储对象
func NewUserRepository() *UserRepository {
	return &UserRepository{
		users:    make(map[int64]*model.User),
		username: make(map[string]*model.User),
		nextID:   1,
	}
}

func (r *UserRepository) Create(user *model.User) (*model.User, error) {
	r.mu.Lock()
	//如果多个请求同时注册用户，可能会同时读写 map。
	defer r.mu.Unlock()
	// 判断用户是否存在
	if _, exists := r.users[user.ID]; exists {
		return nil, fmt.Errorf("user %d already exists", user.ID)
	}

	// 模拟数据库自增组建
	user.ID = r.nextID
	r.nextID++

	// 保存用户
	r.users[user.ID] = user
	r.username[user.Username] = user
	return user, nil
}

// FindByUsername 根据用户名查询用户
func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.username[username]
	if !ok {
		return nil, errors.New("用户不存在")
	}

	return user, nil
}

// FindByID 根据用户 ID 查询用户
func (r *UserRepository) FindByID(id int64) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[id]
	if !ok {
		return nil, errors.New("用户不存在")
	}

	return user, nil
}

func (r *UserRepository) GetAll() ([]*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]*model.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, user)
	}

	return users, nil
}
