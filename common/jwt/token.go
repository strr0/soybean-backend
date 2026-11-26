package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"soybean-backend/config"
)

type CustomClaims struct {
	UserID   uint     `json:"userId"`
	UserName string   `json:"userName"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}

type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

var (
	TokenExpired = errors.New("token is expired")
	TokenInvalid = errors.New("token is invalid")
)

func GenerateToken(cfg config.JWTConfig, userID uint, userName string, roles []string, tokenType TokenType) (string, error) {
	expiration := time.Duration(cfg.Expiration) * time.Hour
	if tokenType == RefreshToken {
		expiration *= 2
	}
	jitter := time.Duration(time.Now().UnixNano()%600) * time.Second
	now := time.Now()
	claims := CustomClaims{
		UserID:   userID,
		UserName: userName,
		Roles:    roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(expiration).Add(jitter)),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   string(tokenType),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(cfg.Secret))
}

func ParseToken(cfg config.JWTConfig, tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, TokenInvalid
		}
		return []byte(cfg.Secret), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) || errors.Is(err, jwt.ErrTokenNotValidYet) {
			return nil, TokenExpired
		}
		return nil, TokenInvalid
	}
	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, TokenInvalid
	}
	return claims, nil
}
