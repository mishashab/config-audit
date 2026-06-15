package app

import (
	"config-audit/app/internal/handlers"
	"config-audit/app/internal/pb"

	"google.golang.org/grpc"
)

type Handlers struct {
	ConfigCheckHandler *handlers.ConfigCheckHandler
}

func NewHandlers(services *Services) *Handlers {
	return &Handlers{
		ConfigCheckHandler: handlers.NewConfigCheckHandler(services.ConfigCheckService),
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
