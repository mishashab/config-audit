package rules

import "config-audit/app/internal/models"

type DebugRule struct{}

func (r DebugRule) Name() string {
	return "debug-log-level"
}

func (r DebugRule) Check(cfg map[string]any) []models.Issue {
	log, ok := cfg["log"].(map[string]any)
	if !ok {
		return nil
	}

	level, ok := log["level"].(string)
	if ok && level == "debug" {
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
