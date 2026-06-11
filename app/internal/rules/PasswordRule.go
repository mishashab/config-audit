package rules

import (
	"config-audit/app/internal/models"
	"strings"
)

type PasswordRule struct{}

func (r PasswordRule) Name() string {
	return "plain-password"
}

func (r PasswordRule) Check(cfg map[string]any) []models.Issue {
	issues := []models.Issue{}
	r.findPasswordsRecursive(cfg, "", &issues)
	return issues
}

func (r PasswordRule) findPasswordsRecursive(data map[string]any, path string, issues *[]models.Issue) {
	for key, value := range data {
		currentPath := key
		if path != "" {
			currentPath = path + "." + key
		}

		if isPasswordKey(key) {
			if _, ok := value.(string); ok {
				*issues = append(*issues, models.Issue{
					Severity: models.HardSeverity,
					Message:  "password stored in plain text at " + currentPath,
					Advice:   "use environment variables or secret storage for " + currentPath,
				})
			}
		}

		if nestedMap, ok := value.(map[string]any); ok {
			r.findPasswordsRecursive(nestedMap, currentPath, issues)
		}
	}
}

func isPasswordKey(key string) bool {
	key = strings.ToLower(key)
	passwordKeywords := []string{"password", "passwd", "pwd", "secret", "token", "key"}
	for _, kw := range passwordKeywords {
		if strings.Contains(key, kw) {
			return true
		}
	}
	return false
}
