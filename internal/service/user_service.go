package service

import (
	"errors"
	"go-mall/internal/model"
	"go-mall/internal/repository"
	"strings"
)

// UserService 负责用户业务逻辑
// handler 不直接操作 repository，而是通过 service 处理业务
type UserService struct {
	userRepo *repository.UserRepository
}

// NewUserService 创建用户业务对象
func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// Register 用户注册
func (s *UserService) Register(req RegisterRequest) (*model.User, error) {
	// 去掉用户输入前后的空格
	username := strings.TrimSpace(req.Username)
	password := strings.TrimSpace(req.Password)
	nickname := strings.TrimSpace(req.Nickname)

	// 参数校验：用户名不能为空
	if username == "" {
		return nil, errors.New("用户名不能为空")
	}

	// 参数校验：密码不能为空
	if password == "" {
		return nil, errors.New("密码不能为空")
	}

	// 简单限制密码长度
	// 当前版本先明文存储，后面会改成 bcrypt 加密
	if len(password) < 6 {
		return nil, errors.New("密码长度不能少于 6 位")
	}

	// 如果昵称为空，默认使用用户名
	if nickname == "" {
		nickname = username
	}

	user := &model.User{
		Username: username,
		Password: password,
		Nickname: nickname,
	}

	return s.userRepo.Create(user)
}

// Login 用户登录
func (s *UserService) Login(req LoginRequest) (*model.User, error) {
	username := strings.TrimSpace(req.Username)
	password := strings.TrimSpace(req.Password)

	if username == "" {
		return nil, errors.New("用户名不能为空")
	}

	if password == "" {
		return nil, errors.New("密码不能为空")
	}

	// 根据用户名查询用户
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 校验密码
	// 当前版本先直接比较明文密码
	// 后面接入加密后，这里会换成 bcrypt.CompareHashAndPassword
	if user.Password != password {
		return nil, errors.New("用户名或密码错误")
	}

	return user, nil
}

// GetProfile 查询用户信息
func (s *UserService) GetProfile(id int64) (*model.User, error) {
	if id <= 0 {
		return nil, errors.New("用户 ID 不合法")
	}

	return s.userRepo.FindByID(id)
}

func (s *UserService) GetAll() ([]*model.User, error) {
	return s.userRepo.GetAll()
}
