package parser

import "fmt"

type AutoParser struct {
	parsers []IParser
}

func NewAutoParser(parsers []IParser) AutoParser {
	return AutoParser{
		parsers: parsers,
	}
}

func (p *AutoParser) Parse(data []byte) (map[string]any, error) {
	for _, parser := range p.parsers {
		if result, err := parser.Parse(data); err == nil {
			return result, nil
		}
	}

	return nil, fmt.Errorf("unssuported config format")
}
