package auth

import (
	"errors"
	"fmt"
	"go-mall/internal/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 是我们自定义的 JWT 载荷
// RegisteredClaims 是 jwt/v5 内置的标准字段，例如过期时间、签发时间等
type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// Manager 负责生成和解析JWT
type Manager struct {
	secret      []byte        // jwt 签名密钥
	expireHours time.Duration // 过去时间
}

// NewManager 创建 JWT 管理器
func NewManager(cfg config.JWTConfig) *Manager {
	return &Manager{
		secret:      []byte(cfg.Secret),
		expireHours: time.Duration(cfg.ExpireHour),
	}
}

// CreateToken GenerateToken 生成 JWT token
func (m *Manager) CreateToken(userID int64, userName string) (string, error) {
	now := time.Now()

	claims := Claims{
		UserID:   userID,
		Username: userName,
		RegisteredClaims: jwt.RegisteredClaims{
			// 过期时间
			ExpiresAt: jwt.NewNumericDate(now.Add(m.expireHours * time.Hour)),
			// 签发时间
			IssuedAt: jwt.NewNumericDate(now),
			//生效时间
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	// 使用 HS256 算法创建 token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 使用密钥签名，生成字符串 token
	return token.SignedString(m.secret)
}

func (m *Manager) ParseToken(tokenString string) (*Claims, error) {
	if tokenString == "" {
		return nil, errors.New("token is empty")
	}
	claims := &Claims{}

	// 解析token
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// 校验签名算法，防止算法混淆攻击
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
