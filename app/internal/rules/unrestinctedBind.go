package rules

import (
	"config-audit/app/internal/models"
	"strings"
)

type UnrestrictedBindRule struct{}

func (r UnrestrictedBindRule) Name() string {
	return "unrestricted-bind"
}

func (r UnrestrictedBindRule) Check(cfg map[string]any) []models.Issue {
	issues := []models.Issue{}
	r.findUnrestrictedBinds(cfg, "", &issues)
	return issues
}

func (r UnrestrictedBindRule) findUnrestrictedBinds(data map[string]any, path string, issues *[]models.Issue) {
	for key, value := range data {
		currentPath := key
		if path != "" {
			currentPath = path + "." + key
		}

		if r.isUnrestrictedBind(key, value) {
			*issues = append(*issues, models.Issue{
				Severity: models.HardSeverity,
				Message:  "unrestricted bind to 0.0.0.0 or :: at " + currentPath,
				Advice:   "specify concrete IP address or restrict network access",
			})
		}

		if nestedMap, ok := value.(map[string]any); ok {
			r.findUnrestrictedBinds(nestedMap, currentPath, issues)
		}
	}
}

func (r UnrestrictedBindRule) isUnrestrictedBind(key string, value any) bool {
	key = strings.ToLower(key)
	bindKeywords := []string{"bind", "host", "address", "listen", "interface"}

	for _, kw := range bindKeywords {
		if strings.Contains(key, kw) {
			if strValue, ok := value.(string); ok {
				return strValue == "0.0.0.0" || strValue == "::"
			}
		}
	}
	return false
}
