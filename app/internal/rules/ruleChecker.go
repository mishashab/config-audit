package rules

import (
	"config-audit/app/internal/models"
	"log/slog"
)

type IRuleChecker interface {
	Run(cfg map[string]any) ([]models.Issue, error)
}

type RuleChecker struct {
	rules  []IRule
	logger *slog.Logger
}

func NewRuleChecker(rules []IRule, logger *slog.Logger) *RuleChecker {
	return &RuleChecker{
		rules:  rules,
		logger: logger,
	}
}

func (e *RuleChecker) Run(cfg map[string]any) ([]models.Issue, error) {
	var all []models.Issue

	for _, rule := range e.rules {
		issues := rule.Check(cfg)
		all = append(all, issues...)
	}

	return all, nil
}
