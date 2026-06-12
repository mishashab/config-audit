package app

import (
	"config-audit/app/internal/rules"
	"log/slog"
)

func registerCheckRules(logger *slog.Logger) []rules.IRule {
	checkRules := []rules.IRule{}

	checkRules = append(checkRules, rules.DebugRule{})
	checkRules = append(checkRules, rules.PasswordRule{})
	checkRules = append(checkRules, rules.EnvDebugRule{})

	for _, rule := range checkRules {
		logger.Info("register CheckRule", "name", rule.Name())
	}

	return checkRules
}
