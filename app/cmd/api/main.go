package main

import (
	_ "config-audit/app/docs"
	"config-audit/app/internal/app"
	"config-audit/app/pkg/config"
)

// @title Config Audit Microservice
// @version 1.0
// @BasePath /api/v1
func main() {
	cfg := config.LoadConfig()
	application := app.NewApp(cfg)
	application.RunService()
}
