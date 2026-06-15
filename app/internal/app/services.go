package app

import (
	parser "config-audit/app/internal/configParser"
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
	ruleChecker := rules.NewRuleChecker(checkRules, log)
	autoParser := parser.NewAutoParser(parsers)
	return &Services{
		ConfigCheckService: services.NewConfigCheckService(ruleChecker, autoParser, log),
	}
}
