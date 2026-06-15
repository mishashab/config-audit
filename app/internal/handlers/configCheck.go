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
	logger.Debug(
		"[gRPC-debug] Registering ConfigCheckHandler",
		"service", "ConfigCheckService",
		"method", "CheckFileConfig",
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

func (cc *ConfigCheckHandler) CheckFileConfig(
	stream pb.ConfigCheckService_CheckFileConfigServer,
) error {

	cc.logger.Info(
		"[gRPC-info] Starting CheckFileConfig call",
		"remote_addr", getRemoteAddr(stream.Context()),
	)

	var fileData bytes.Buffer

	for {
		req, err := stream.Recv()

		if err == io.EOF {
			break
		}

		if err != nil {
			cc.logger.Error(
				"[gRPC-error] Failed to receive file chunk",
				"error", err,
				"remote_addr", getRemoteAddr(stream.Context()),
			)

			return err
		}

		if _, err := fileData.Write(req.Chunk); err != nil {
			cc.logger.Error(
				"[gRPC-error] Failed to write file chunk",
				"error", err,
				"remote_addr", getRemoteAddr(stream.Context()),
			)

			return err
		}
	}

	config := fileData.String()

	issues, err := cc.serv.Audit(
		stream.Context(),
		config,
		false,
	)

	if err != nil {
		cc.logger.Error(
			"[gRPC-error] Audit service failed in CheckFileConfig",
			"error", err,
			"file_size", len(config),
			"remote_addr", getRemoteAddr(stream.Context()),
		)

		return err
	}

	resp := &pb.CheckConfigResponse{
		Ok:     len(issues) == 0,
		Issues: make([]*pb.Issue, 0, len(issues)),
	}

	for _, issue := range issues {
		resp.Issues = append(resp.Issues, &pb.Issue{
			Message:  issue.Message,
			Severity: string(issue.Severity),
			Advice:   issue.Advice,
		})
	}

	cc.logger.Info(
		"[gRPC-info] CheckFileConfig completed successfully",
		"issues_count", len(issues),
		"ok", resp.Ok,
		"file_size", len(config),
		"remote_addr", getRemoteAddr(stream.Context()),
	)

	if err = stream.SendAndClose(resp); err != nil {
		cc.logger.Error(
			"[gRPC-error] Failed to send response to CheckFileConfig",
			"error",
			err,
		)
		return err
	}

	return nil
}

func getRemoteAddr(ctx context.Context) string {
	peer, ok := peer.FromContext(ctx)
	if ok {
		return peer.Addr.String()
	}
	return "unknown"
}
