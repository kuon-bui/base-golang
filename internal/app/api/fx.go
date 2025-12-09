package api

import (
	"fx-example/internal/app/api/server"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"api",
	fx.Provide(
		server.NewGinEngine,
		server.NewHttpServer,
	),
)
