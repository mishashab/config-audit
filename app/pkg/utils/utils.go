package utils

import (
	"encoding/json"
	"strings"
)

func NormalizeEscapedConfig(s string) string {
	if !strings.Contains(s, `\n`) && !strings.Contains(s, `\"`) && !strings.Contains(s, `\t`) {
		return s
	}

	var decoded string
	b, _ := json.Marshal(s)
	if err := json.Unmarshal(b, &decoded); err == nil {
		return decoded
	}

	return s
}
