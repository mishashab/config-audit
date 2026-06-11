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
		//if stopOnError && len(issues) > 0 {
		//	// создаю искуственную ошибку, чтобы выходить из выполнения, при наличии проблем.
		//	return nil, fmt.Errorf("%s: %s. %s", issues[0].Severity, issues[0].Message, issues[0].Advice)
		//}
		all = append(all, issues...)
	}

	return all, nil
}
