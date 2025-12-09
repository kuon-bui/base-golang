package jwtprovider

import (
	"encoding/json"
	"errors"
	"fmt"
	"fx-example/internal/pkg/config"
	"fx-example/internal/pkg/logger"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type UserPayload struct {
	UserID    uuid.UUID `json:"userId"`
	FullName  string    `json:"fullName"`
	Email     string    `json:"email"`
	IsRefresh bool      `json:"isRefresh"`
}

type JwtProvider struct {
	config *config.Config
	logger *logger.Logger
}

type CustomClaims struct {
	jwt.RegisteredClaims
	UserPayload
}

var jwtSecretSignedData []byte

func NewJwtProvider(config *config.Config, logger *logger.Logger) *JwtProvider {
	jwtSecretSignedData = []byte(config.Jwt.Secret)
	return &JwtProvider{
		config: config,
		logger: logger,
	}
}

func (p *JwtProvider) generate(userPayload UserPayload, key string, expire uint32) (string, error) {
	now := time.Now()
	claims := CustomClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.New().String(),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expire) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-time.Minute)),
		},
		UserPayload: userPayload,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(key))

	return tokenString, err
}

func (p *JwtProvider) GenerateToken(userPayload UserPayload) (string, error) {
	return p.generate(userPayload, p.config.Jwt.Secret, p.config.Jwt.ExpiresAt)
}

func (p *JwtProvider) GenerateRefreshToken(userPayload UserPayload) (string, error) {
	userPayload.IsRefresh = true

	return p.generate(userPayload, p.config.Jwt.RefreshSecret, p.config.Jwt.RefreshExpire)
}

func (p *JwtProvider) validate(tokenString string, key string, isRefresh bool) (*UserPayload, error) {
	tokenInvalid := errors.New("claims not valid")
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(key), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok {
		if !isRefresh && claims.UserPayload.IsRefresh {
			return nil, tokenInvalid
		}

		if isRefresh && !claims.UserPayload.IsRefresh {
			return nil, tokenInvalid
		}

		return &claims.UserPayload, nil
	} else {
		return nil, tokenInvalid
	}
}

func (p *JwtProvider) ValidateToken(tokenString string) (*UserPayload, error) {
	return p.validate(tokenString, p.config.Jwt.Secret, false)
}

func (p *JwtProvider) ValidateRefreshToken(tokenString string) (*UserPayload, error) {
	return p.validate(tokenString, p.config.Jwt.RefreshSecret, true)
}

func CreateSignedData[T any](data T, expiration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"data": data,
		"exp":  time.Now().Add(expiration).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecretSignedData)
}

func ParseSignedData[T any](tokenString string) (T, error) {
	var data T

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return jwtSecretSignedData, nil
	})

	if err != nil {
		return data, err
	}

	// Lấy dữ liệu từ claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if val, exists := claims["data"]; exists {
			// Convert val (map[string]interface{}) thành JSON
			jsonData, err := json.Marshal(val)
			if err != nil {
				return data, err
			}

			// Parse JSON thành kiểu dữ liệu T
			err = json.Unmarshal(jsonData, &data)
			if err != nil {
				return data, err
			}
		}
	}

	return data, nil
}
