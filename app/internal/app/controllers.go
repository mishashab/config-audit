package app

import "config-audit/app/internal/controller"

type Controllers struct {
	ConfigCheckController *controller.ConfigCheck
}

func NewContollers(services *Services) *Controllers {
	return &Controllers{
		ConfigCheckController: controller.NewConfigCheck(services.ConfigCheckService),
	}
}
