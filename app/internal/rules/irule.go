package rules

import "config-audit/app/internal/models"

type IRule interface {
	Name() string
	Check(cfg map[string]any) []models.Issue
}
