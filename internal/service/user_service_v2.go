package service

import (
	"errors"
	"go-mall/internal/auth"
	"go-mall/internal/model"
	"go-mall/internal/repository"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// UserService 负责用户业务逻辑
// handler 不直接操作 repository，而是通过 service 处理业务
type UserServiceV2 struct {
	userRepo   *repository.UserRepositoryV2
	jwtManager *auth.Manager
}

// NewUserService 创建用户业务对象
func NewUserServiceV2(userRepo *repository.UserRepositoryV2, jwtManager *auth.Manager) *UserServiceV2 {
	return &UserServiceV2{userRepo: userRepo, jwtManager: jwtManager}
}

// Register 用户注册
func (s *UserServiceV2) Register(req RegisterRequest) (*model.User, error) {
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

	// 使用 bcrypt 对明文密码进行哈希处理
	// bcrypt.DefaultCost 当前默认成本是 10
	// 成本越高越安全，但计算越慢
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("密码处理失败")
	}

	user := &model.User{
		Username: username,

		// 数据库里保存的是密码哈希，不是明文密码
		Password: string(hashedPassword),

		Nickname: nickname,
	}
	return s.userRepo.Create(user)
}

// Login 用户登录
func (s *UserServiceV2) Login(req LoginRequest) (*LoginResponse, error) {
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

	// 使用 bcrypt 校验密码
	// 第一个参数是数据库里保存的密码哈希
	// 第二个参数是用户本次输入的明文密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 登录成功后生成 JWT token
	token, err := s.jwtManager.CreateToken(user.ID, user.Username)
	if err != nil {
		return nil, errors.New("生成 token 失败")
	}

	return &LoginResponse{
		Token: token,
	}, nil
	//return user, nil
}

// GetProfile 查询用户信息
func (s *UserServiceV2) GetProfile(id int64) (*model.User, error) {
	if id <= 0 {
		return nil, errors.New("用户 ID 不合法")
	}

	return s.userRepo.FindByID(id)
}
