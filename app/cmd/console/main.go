package main

import (
	"config-audit/app/internal/app"
	"config-audit/app/pkg/config"
)

func main() {
	cfg := config.LoadConfig()
	app := app.NewApp(cfg)
	app.RunConsole()
}
