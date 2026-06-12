package processor

import (
	"config-audit/app/internal/models"
	"config-audit/app/internal/rules"
	"log/slog"
)

type IEngine interface {
	Run(cfg map[string]any) ([]models.Issue, error)
}

type Engine struct {
	rules  []rules.IRule
	logger *slog.Logger
}

func NewEngine(rules []rules.IRule, logger *slog.Logger) *Engine {
	return &Engine{
		rules:  rules,
		logger: logger,
	}
}

func (e *Engine) Run(cfg map[string]any) ([]models.Issue, error) {
	var all []models.Issue

	for _, rule := range e.rules {
		issues := rule.Check(cfg)
		all = append(all, issues...)
	}

	return all, nil
}
