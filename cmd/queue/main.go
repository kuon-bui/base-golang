package main

import (
	asynqserver "fx-example/internal/app/asynq"
	"fx-example/internal/pkg/tracer"
	"fx-example/internal/queue"

	"go.uber.org/fx"
)

func main() {
	fx.New(
		tracer.Module,
		queue.Module,
		fx.Invoke(asynqserver.RunServer),
	).Run()
}
