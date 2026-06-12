package parser

import "encoding/json"

type JSONParser struct{}

func (p JSONParser) Parse(data []byte) (map[string]any, error) {
	var result map[string]any

	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func (p JSONParser) Name() string {
	return "JSONParser"
}
