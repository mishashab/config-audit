package parser

import (
	"gopkg.in/yaml.v3"
)

type YAMLParser struct{}

func (p YAMLParser) Parse(data []byte) (map[string]any, error) {
	var result map[string]any

	if err := yaml.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func (p YAMLParser) Name() string {
	return "YAMLParser"
}
