package service

// RegisterRequest 用户注册请求参数
type RegisterRequest struct {
	Username string `json:"username"` // 用户名
	Password string `json:"password"` // 密码
	Nickname string `json:"nickname"` // 昵称
}

// LoginRequest 用户登录请求参数
type LoginRequest struct {
	Username string `json:"username"` // 用户名
	Password string `json:"password"` // 密码
}

// LoginResponse 用户登录响应
type LoginResponse struct {
	Token string `json:"token"` // 登录成功后返回的 JWT token
}
