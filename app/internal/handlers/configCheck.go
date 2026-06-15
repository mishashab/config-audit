package handlers

import (
	"bytes"
	"config-audit/app/internal/pb"
	"config-audit/app/internal/services"
	"config-audit/app/pkg/utils"
	"context"
	"io"
	"log/slog"

	"google.golang.org/grpc/peer"
)

type ConfigCheckHandler struct {
	pb.UnimplementedConfigCheckServiceServer

	serv   services.IConfigCheckService
	logger *slog.Logger
}

func NewConfigCheckHandler(
	serv services.IConfigCheckService,
	logger *slog.Logger,
) *ConfigCheckHandler {
	logger.Debug(
		"[gRPC-debug] Registering ConfigCheckHandler",
		"service", "ConfigCheckService",
		"method", "CheckConfig",
		"handler_location", "config-audit/app/internal/grpc/handlers.NewConfigCheckHandler",
	)
	return &ConfigCheckHandler{
		serv:   serv,
		logger: logger,
	}
}

func (cc *ConfigCheckHandler) CheckConfig(
	ctx context.Context,
	req *pb.CheckConfigRequest,
) (*pb.CheckConfigResponse, error) {
	// Логирование начала вызова
	cc.logger.Info(
		"[gRPC-info] Starting CheckConfig call",
		"request_id", ctx.Value("request_id"),
		"config_length", len(req.Config),
		"remote_addr", getRemoteAddr(ctx),
	)

	config := utils.NormalizeEscapedConfig(req.Config)

	issues, err := cc.serv.Audit(
		ctx,
		config,
		false,
	)

	if err != nil {
		cc.logger.Error(
			"[gRPC-error] Audit service failed in CheckConfig",
			"error", err,
			"config_length", len(config),
			"remote_addr", getRemoteAddr(ctx),
		)
		return nil, err
	}

	resp := &pb.CheckConfigResponse{
		Ok: len(issues) == 0,
	}

	for _, issue := range issues {
		resp.Issues = append(
			resp.Issues,
			&pb.Issue{
				Message:  issue.Message,
				Severity: string(issue.Severity),
				Advice:   issue.Advice,
			},
		)
	}

	cc.logger.Info(
		"[gRPC-info] CheckConfig completed successfully",
		"issues_count", len(issues),
		"ok", resp.Ok,
		"config_length", len(config),
		"remote_addr", getRemoteAddr(ctx),
	)

	return resp, nil
}
