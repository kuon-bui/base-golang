package jwtprovider

import (
	"base-go/internal/pkg/config"
	"base-go/internal/pkg/logger"
	"base-go/internal/pkg/redis"
	"context"
	"errors"
	"fmt"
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
	config           *config.Config
	logger           *logger.Logger
	rds              *redis.Redis
	jwtSecret        []byte
	jwtRefreshSecret []byte
}

type CustomClaims struct {
	jwt.RegisteredClaims
	UserPayload
}

func NewJwtProvider(config *config.Config, logger *logger.Logger) *JwtProvider {
	return &JwtProvider{
		config:           config,
		logger:           logger,
		rds:              redis.GetRedis(),
		jwtSecret:        []byte(config.Jwt.Secret),
		jwtRefreshSecret: []byte(config.Jwt.RefreshSecret),
	}
}

func (p *JwtProvider) generate(userPayload UserPayload) (string, string, error) {
	now := time.Now()
	id := uuid.New().String()
	registeredClaims := jwt.RegisteredClaims{
		ID:        id,
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(p.config.Jwt.ExpiresAt) * time.Second)),
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now.Add(-time.Minute)),
	}
	claims := CustomClaims{
		RegisteredClaims: registeredClaims,
		UserPayload:      userPayload,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(p.jwtSecret)
	if err != nil {
		return "", "", err
	}

	claims.RegisteredClaims.ExpiresAt = jwt.NewNumericDate(
		now.Add(time.Duration(p.config.Jwt.RefreshExpire) * time.Second),
	)
	claims.UserPayload.IsRefresh = true
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	refreshTokenString, err := refreshToken.SignedString(p.jwtRefreshSecret)
	if err != nil {
		return "", "", err
	}

	return tokenString, refreshTokenString, err
}

// GenerateToken generates a JWT token and a refresh token for the given user payload.
// The tokens are signed using the secret and expiration time defined in the configuration.
// Returns the generated token, refresh token, and any error encountered.
func (p *JwtProvider) GenerateToken(userPayload UserPayload) (string, string, error) {
	return p.generate(userPayload)
}

func (p *JwtProvider) validate(ctx context.Context, tokenString string, isRefresh bool) (*UserPayload, error) {
	tokenInvalid := errors.New("claims not valid")
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		if isRefresh {
			return p.jwtRefreshSecret, nil
		}

		return p.jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok {
		valid, err := p.checkValidTokenId(ctx, claims.ID)
		if err != nil {
			return nil, err
		}

		if !valid {
			return nil, tokenInvalid
		}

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

func (p *JwtProvider) ValidateToken(ctx context.Context, tokenString string) (*UserPayload, error) {
	return p.validate(ctx, tokenString, false)
}

func (p *JwtProvider) ValidateRefreshToken(ctx context.Context, tokenString string) (*UserPayload, error) {
	return p.validate(ctx, tokenString, true)
}

func (p *JwtProvider) checkValidTokenId(ctx context.Context, tokenID string) (bool, error) {
	isBlocked, err := p.rds.Client().Get(ctx, tokenID).Bool()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return true, nil
		}

		return false, err
	}

	return !isBlocked, nil
}
