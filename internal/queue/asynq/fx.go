package asynq

import (
	"fx-example/internal/pkg/common"
	"fx-example/internal/queue/asynq/pkg/mail"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"asynq",
	fx.Provide(
		NewAsynqServer,
		NewAsynqServerMux,
	),
	common.AsWorkerManager(mail.NewMailDeliverWorker),
)
