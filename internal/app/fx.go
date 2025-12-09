package app

import (
	"fx-example/internal/pkg/config"
	"fx-example/internal/pkg/gorm"
	jwtprovider "fx-example/internal/pkg/jwt_provider"
	"fx-example/internal/pkg/logger"
	"fx-example/internal/pkg/redis"
	"fx-example/internal/pkg/repo"
	"fx-example/internal/pkg/tracer"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"app",
	fx.Provide(
		config.LoadConfig,
		gorm.ConnectGORM,
		redis.ConnectRedis,
		redis.NewRedis,
		tracer.InitTracer,
		logger.NewLogger,
		jwtprovider.NewJwtProvider,
	),
	repo.Module,
)
