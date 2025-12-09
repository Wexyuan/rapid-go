package jwt

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	"github.com/golang-jwt/jwt/v5"
)

// Claims JWT声明结构体
type Claims struct {
	UserID               uint   `json:"userId"` // 用户ID
	Email                string `json:"email"`  // 用户邮箱
	Role                 int    `json:"role"`   // 用户角色
	jwt.RegisteredClaims        // JWT标准声明
}

// JWT JWT工具结构体
type JWT struct {
	secretKey     string        // JWT密钥
	accessExpiry  time.Duration // 访问令牌过期时间
	refreshExpiry time.Duration // 刷新令牌过期时间
	issuer        string        // JWT颁发者
}

// NewJWT 创建JWT工具实例
func NewJWT(config *config.Config) *JWT {
	return &JWT{
		secretKey:     config.Conf.JWT.Secret,
		accessExpiry:  time.Duration(config.Conf.JWT.AccessExpiry) * time.Minute,
		refreshExpiry: time.Duration(config.Conf.JWT.RefreshExpiry) * 24 * time.Hour,
		issuer:        config.Conf.JWT.Issuer,
	}
}

// GenerateAccessToken 生成访问令牌
func (j *JWT) GenerateAccessToken(userID uint, email string, role int) (string, int64, error) {
	now := time.Now()
	expiresAt := now.Add(j.accessExpiry)

	// 创建JWT声明
	claims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt), // 过期时间
			IssuedAt:  jwt.NewNumericDate(now),       // 签发时间
			NotBefore: jwt.NewNumericDate(now),       // 生效时间
			Issuer:    j.issuer,                      // 颁发者
		},
	}

	// 使用HS256算法签名令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(j.secretKey))
	if err != nil {
		return "", 0, err
	}

	return tokenString, expiresAt.Unix(), nil
}

// ValidateAccessToken 验证访问令牌
func (j *JWT) ValidateAccessToken(tokenString string) (*Claims, error) {
	// 解析并验证令牌
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.secretKey), nil
	})

	if err != nil {
		// 处理令牌过期错误
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, fmt.Errorf("token expired")
		}
		return nil, fmt.Errorf("token invalid")
	}

	// 提取声明
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("token invalid")
}

// GenerateRefreshToken 生成刷新令牌
func (j *JWT) GenerateRefreshToken() (string, error) {
	// 生成32字节随机数据
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	// 使用URL安全的Base64编码
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// GetRefreshExpiry 获取刷新令牌过期时间
func (j *JWT) GetRefreshExpiry() time.Duration {
	return j.refreshExpiry
}
