package app

import "config-audit/app/internal/controller"

type Controllers struct {
	ConfigCheckController *controller.ConfigCheckCtrl
}

func NewContollers(services *Services) *Controllers {
	return &Controllers{
		ConfigCheckController: controller.NewConfigCheckCtrl(services.ConfigCheckService),
	}
}
