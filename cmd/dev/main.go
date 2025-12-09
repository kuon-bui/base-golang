package main

import (
	"fx-example/internal/app"
	"fx-example/internal/app/api"
	"fx-example/internal/app/api/server"
	"fx-example/internal/pkg/tracer"

	"go.uber.org/fx"
)

func main() {
	fx.New(
		app.Module,
		api.Module,
		tracer.Module,
		fx.Invoke(server.RunServer),
	).Run()
}
