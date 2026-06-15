package grpcserver

import (
	"net"

	"google.golang.org/grpc"
)

type Server struct {
	grpcServer *grpc.Server
	listener   net.Listener
}

func CreateServer(
	cfg GRPCServerConfig,
	opts ...grpc.ServerOption,
) (*Server, error) {

	lis, err := net.Listen(
		"tcp",
		cfg.Host+":"+cfg.Port,
	)
	if err != nil {
		return nil, err
	}

	return &Server{
		grpcServer: grpc.NewServer(opts...),
		listener:   lis,
	}, nil
}

func (s *Server) Serve() error {
	return s.grpcServer.Serve(s.listener)
}

func (s *Server) GracefulStop() {
	s.grpcServer.GracefulStop()
}

func (s *Server) Server() *grpc.Server {
	return s.grpcServer
}
