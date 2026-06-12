package services

import (
	parser "config-audit/app/internal/configParser"
	"config-audit/app/internal/models"
	"config-audit/app/internal/processor"
	"context"
	"fmt"
	"log/slog"
	"os"
)

type IConfigCheckService interface {
	Audit(ctx context.Context, configText string, writeTroubles bool) ([]models.Issue, error)
	AuditFromPath(ctx context.Context, configPath string, writeTroubles bool) ([]models.Issue, error)
}

type ConfigCheckService struct {
	checkEngine processor.IEngine
	parser      parser.AutoParser
	logger      *slog.Logger
}

func NewConfigCheckService(checkEngine processor.IEngine, parser parser.AutoParser, logger *slog.Logger) *ConfigCheckService {
	return &ConfigCheckService{
		checkEngine: checkEngine,
		parser:      parser,
		logger:      logger,
	}
}

func (s *ConfigCheckService) Audit(ctx context.Context, configText string, writeTroubles bool) ([]models.Issue, error) {
	var configMap map[string]interface{}
	var err error

	if configMap, err = s.parser.Parse([]byte(configText)); err != nil {
		return nil, fmt.Errorf("parse config error: %w", err)
	}

	issues, err := s.checkEngine.Run(configMap)
	if err != nil {
		s.logger.Error(err.Error())
		return nil, err
	}

	if writeTroubles {
		for _, issue := range issues {
			fmt.Printf("%s: %s. %s\n", issue.Severity, issue.Message, issue.Advice)
		}
	}

	return issues, nil
}

func (s *ConfigCheckService) AuditFromPath(ctx context.Context, filepath string, writeTroubles bool) ([]models.Issue, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("Cannot open file: %s. Error: %w", filepath, err)
	}

	return s.Audit(ctx, string(data), writeTroubles)
}
