package service

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AuthService 认证服务接口
type AuthService interface {
	GenerateToken(userID string) (string, string, int, error)
	ValidateToken(token string) (*Claims, error)
	RefreshToken(refreshToken string) (string, string, int, error)
}

// Claims JWT claims
type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

type authService struct {
	secret        string
	expiresIn     time.Duration
	refreshExpiry time.Duration
}

// NewAuthService 创建认证服务
func NewAuthService(secret string, expiresIn int) AuthService {
	return &authService{
		secret:        secret,
		expiresIn:     time.Duration(expiresIn) * time.Second,
		refreshExpiry: time.Duration(expiresIn*7) * time.Second, // refresh token 7倍有效期
	}
}

// GenerateToken 生成访问令牌和刷新令牌
func (s *authService) GenerateToken(userID string) (string, string, int, error) {
	now := time.Now()

	// 访问令牌
	accessClaims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.expiresIn)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(s.secret))
	if err != nil {
		return "", "", 0, err
	}

	// 刷新令牌
	refreshClaims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ID:        "refresh",
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(s.secret))
	if err != nil {
		return "", "", 0, err
	}

	return accessTokenString, refreshTokenString, int(s.expiresIn.Seconds()), nil
}

// ValidateToken 验证令牌
func (s *authService) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// RefreshToken 刷新令牌
func (s *authService) RefreshToken(refreshToken string) (string, string, int, error) {
	claims, err := s.ValidateToken(refreshToken)
	if err != nil {
		return "", "", 0, err
	}

	// 验证是否是刷新令牌
	if claims.ID != "refresh" {
		return "", "", 0, errors.New("invalid refresh token")
	}

	return s.GenerateToken(claims.UserID)
}

// AppLockService 应用锁服务接口
type AppLockService interface {
	SetLock(ctx context.Context, userID string, password string) error
	VerifyLock(ctx context.Context, userID string, password string) (bool, error)
	UpdateLock(ctx context.Context, userID string, oldPassword string, newPassword string) error
	RemoveLock(ctx context.Context, userID string, password string) error
	IsLocked(ctx context.Context, userID string) (bool, error)
}
