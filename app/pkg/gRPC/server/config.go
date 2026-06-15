package grpcserver

import "time"

type GRPCServerConfig struct {
	Host                    string        `yaml:"host" env:"GRPC_HOST"`
	Port                    string        `yaml:"port" env:"GRPC_PORT"`
	GracefulShutdownTimeout time.Duration `yaml:"graceful_shutdown_timeout" env:"GRPC_GRACEFUL_SHUTDOWN_TIMEOUT"`
}
