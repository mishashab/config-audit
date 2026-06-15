package app

import (
	parser "config-audit/app/internal/configParser"
	"log/slog"
)

func registerParser(logger *slog.Logger) []parser.IParser {
	parsers := []parser.IParser{}

	parsers = append(parsers, parser.JSONParser{})
	parsers = append(parsers, parser.YAMLParser{})

	for _, parser := range parsers {
		logger.Debug("register ParserFormats", "name", parser.Name())
	}

	return parsers
}
