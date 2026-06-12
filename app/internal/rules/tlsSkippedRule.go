package rules

import (
	"config-audit/app/internal/models"
	"strings"
)

type TLSSkipVerificationRule struct{}

func (r TLSSkipVerificationRule) Name() string {
	return "tls-skip-verification"
}

func (r TLSSkipVerificationRule) Check(cfg map[string]any) []models.Issue {
	issues := []models.Issue{}
	r.findTLSSkipVerifications(cfg, "", &issues)
	return issues
}

func (r TLSSkipVerificationRule) findTLSSkipVerifications(data map[string]any, path string, issues *[]models.Issue) {
	for key, value := range data {
		currentPath := key
		if path != "" {
			currentPath = path + "." + key
		}

		if r.isTLSSkipVerification(key, value) {
			*issues = append(*issues, models.Issue{
				Severity: models.HardSeverity,
				Message:  "TLS certificate verification disabled at " + currentPath,
				Advice:   "enable TLS certificate verification for secure connections",
			})
		}

		if nestedMap, ok := value.(map[string]any); ok {
			r.findTLSSkipVerifications(nestedMap, currentPath, issues)
		}
	}
}

func (r TLSSkipVerificationRule) isTLSSkipVerification(key string, value any) bool {
	key = strings.ToLower(key)
	tlsKeywords := []string{
		"skipverify", "insecure", "tlsverify",
		"certverify", "sslverify", "verifytls",
	}

	for _, kw := range tlsKeywords {
		if strings.Contains(key, kw) {
			switch v := value.(type) {
			case bool:
				return v == true
			case string:
				v = strings.ToLower(v)
				return v == "true" || v == "1" || v == "yes" || v == "on"
			}
		}
	}
	return false
}
