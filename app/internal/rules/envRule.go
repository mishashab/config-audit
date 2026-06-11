package rules

import "config-audit/app/internal/models"

type EnvDebugRule struct{}

func (r EnvDebugRule) Name() string {
	return "debug-log-level"
}

func (r EnvDebugRule) Check(cfg map[string]any) []models.Issue {
	env, ok := cfg["env"].(string)
	if !ok {
		return nil
	}

	if ok && env != "prod" {
		return []models.Issue{
			{
				Severity: models.LowSeverity,
				Message:  "debug logging enabled",
				Advice:   "use info or higher in production",
			},
		}
	}

	return nil
}
