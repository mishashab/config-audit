package app

import (
	"config-audit/app/internal/handlers"
	"config-audit/app/internal/pb"
	"log/slog"

	"google.golang.org/grpc"
)

type Handlers struct {
	ConfigCheckHandler *handlers.ConfigCheckHandler
}

func NewHandlers(services *Services, logger *slog.Logger) *Handlers {
	return &Handlers{
		ConfigCheckHandler: handlers.NewConfigCheckHandler(services.ConfigCheckService, logger),
	}
}

func registerHandlers(
	server *grpc.Server,
	handlers *Handlers,
) {
	pb.RegisterConfigCheckServiceServer(
		server,
		handlers.ConfigCheckHandler,
	)
}
