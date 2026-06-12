package rules

import (
	"config-audit/app/internal/models"
	"strings"
)

type OldAlgoRule struct{}

func (r OldAlgoRule) Name() string {
	return "old-algorithm"
}

func (r OldAlgoRule) Check(cfg map[string]any) []models.Issue {
	issues := []models.Issue{}
	r.findOldAlgorithmsRecursive(cfg, "", &issues)
	return issues
}

func (r OldAlgoRule) findOldAlgorithmsRecursive(data map[string]any, path string, issues *[]models.Issue) {
	for key, value := range data {
		currentPath := key
		if path != "" {
			currentPath = path + "." + key
		}

		// Проверяем значение на наличие устаревших алгоритмов
		if algo, ok := value.(string); ok {
			if isOldEncryptionAlgorithm(algo) {
				*issues = append(*issues, models.Issue{
					Severity: models.HardSeverity,
					Message:  "Use of deprecated encryption algorithm '" + algo + "' at " + currentPath,
					Advice:   "Replace with modern secure algorithm (AES-256, ChaCha20, etc.)",
				})
			}
		}

		if nestedMap, ok := value.(map[string]any); ok {
			r.findOldAlgorithmsRecursive(nestedMap, currentPath, issues)
		}
	}
}

func isOldEncryptionAlgorithm(algo string) bool {
	algo = strings.ToLower(strings.TrimSpace(algo))

	oldAlgorithms := []string{
		"md5",
		"sha1",
		"des",
		"3des",
		"rc4",
		"blowfish",
		"idea",
		"rsa1024",
		"dh1024",
	}

	for _, old := range oldAlgorithms {
		if strings.Contains(algo, old) {
			return true
		}
	}
	return false
}
