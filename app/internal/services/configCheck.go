package services

import (
	"config-audit/app/internal/models"
	"config-audit/app/internal/processor"
	"context"
	"encoding/json"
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
	logger      *slog.Logger
}

func NewConfigCheckService(checkEngine processor.IEngine, logger *slog.Logger) *ConfigCheckService {
	return &ConfigCheckService{
		checkEngine: checkEngine,
		logger:      logger,
	}
}

func (s *ConfigCheckService) Audit(ctx context.Context, configText string, writeTroubles bool) ([]models.Issue, error) {
	var configMap map[string]interface{}
	if err := json.Unmarshal([]byte(configText), &configMap); err != nil {
		return nil, fmt.Errorf("Config is not a valid JSON map")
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
