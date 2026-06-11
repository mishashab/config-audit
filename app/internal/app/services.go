package app

import (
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
	log *slog.Logger,
) *Services {
	checkEngine := processor.NewEngine(checkRules, log)
	return &Services{
		ConfigCheckService: services.NewConfigCheckService(checkEngine, log),
	}
}
