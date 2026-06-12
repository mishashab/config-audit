package app

import (
	"config-audit/app/internal/models"
	"config-audit/app/pkg/config"
	"config-audit/app/pkg/logger"
	"context"
	"io"
	"log/slog"
	"os"

	"github.com/spf13/pflag"
)

type App struct {
	Cfg      *config.Config
	Log      *slog.Logger
	Services *Services
	//Controllers    *Controllers
	//Router         *gin.Engine
}

func NewApp(cfg *config.Config) *App {
	log := logger.SetupLogger(cfg.Env)
	log.Info("starting app")

	checkRules := registerCheckRules(log)
	parsers := registerParser(log)
	services := NewServices(checkRules, parsers, log)

	return &App{
		Cfg:      cfg,
		Log:      log,
		Services: services,
	}
}

func (a *App) RunConsole() {
	var (
		silent bool
		stdin  bool
		issues []models.Issue
	)

	pflag.BoolVarP(&silent, "silent", "s", false, "do not exit on errors")
	pflag.BoolVar(&stdin, "stdin", false, "read from stdin instead of file")
	pflag.Parse()

	args := pflag.Args()

	ctx := context.Background()

	var err error

	if stdin {
		data, readErr := io.ReadAll(os.Stdin)
		if readErr != nil {
			a.Log.Error(readErr.Error())
			if !silent {
				os.Exit(1)
			}
			return
		}

		text := string(data)
		issues, err = a.Services.ConfigCheckService.Audit(ctx, text, true)
	} else {
		if len(args) < 1 {
			a.Log.Error("config path is required")
			os.Exit(1)
			return
		}

		path := args[0]
		issues, err = a.Services.ConfigCheckService.AuditFromPath(ctx, path, true)
	}

	if err != nil {
		a.Log.Error(err.Error())
		os.Exit(1)
	}

	if !silent && len(issues) > 0 {
		os.Exit(1)
	} else {
		os.Exit(0)
	}
}
