package handlers

import (
	"config-audit/app/pkg/utils"
	"context"

	"config-audit/app/internal/pb"
	"config-audit/app/internal/services"
)

type ConfigCheckHandler struct {
	pb.UnimplementedConfigCheckServiceServer

	serv services.IConfigCheckService
}

func NewConfigCheckHandler(
	serv services.IConfigCheckService,
) *ConfigCheckHandler {
	return &ConfigCheckHandler{
		serv: serv,
	}
}

func (cc *ConfigCheckHandler) CheckConfig(
	ctx context.Context,
	req *pb.CheckConfigRequest,
) (*pb.CheckConfigResponse, error) {

	config := utils.NormalizeEscapedConfig(req.Config)

	issues, err := cc.serv.Audit(
		ctx,
		config,
		false,
	)

	if err != nil {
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

	return resp, nil
}
