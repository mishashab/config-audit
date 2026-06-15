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
	checkRules = append(checkRules, rules.OldAlgoRule{})
	checkRules = append(checkRules, rules.TLSSkipVerificationRule{})
	checkRules = append(checkRules, rules.UnrestrictedBindRule{})

	for _, rule := range checkRules {
		logger.Debug("register CheckRule", "name", rule.Name())
	}

	return checkRules
}
