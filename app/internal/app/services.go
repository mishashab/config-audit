package app

import (
	parser "config-audit/app/internal/configParser"
	"config-audit/app/internal/processor"
	"config-audit/app/internal/rules"
	"config-audit/app/internal/services"
	"log/slog"
)

type Services struct {
	ConfigCheckService services.IConfigCheckService
}

func NewServices(
	checkRules []rules.IRule,
	parsers []parser.IParser,
	log *slog.Logger,
) *Services {
	checkEngine := processor.NewEngine(checkRules, log)
	autoParser := parser.NewAutoParser(parsers)
	return &Services{
		ConfigCheckService: services.NewConfigCheckService(checkEngine, autoParser, log),
	}
}
