package app

import (
	"config-audit/app/internal/models"
	"config-audit/app/pkg/config"
	grpcserver "config-audit/app/pkg/gRPC/server"
	httpserver "config-audit/app/pkg/http/server"
	"config-audit/app/pkg/logger"
	"context"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/pflag"
)

type App struct {
	Cfg          *config.Config
	Log          *slog.Logger
	Services     *Services
	Controllers  *Controllers
	Router       *gin.Engine
	grpcHandlers *Handlers
}

func NewApp(cfg *config.Config) *App {
	log := logger.SetupLogger(cfg.Env)
	log.Info("starting app")

	checkRules := registerCheckRules(log)
	parsers := registerParser(log)
	services := NewServices(checkRules, parsers, log)
	controllers := NewContollers(services)
	if cfg.Env == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	routes := NewRouter(controllers)
	handlers := NewHandlers(services, log)

	return &App{
		Cfg:          cfg,
		Log:          log,
		Services:     services,
		Controllers:  controllers,
		Router:       routes,
		grpcHandlers: handlers,
	}
}

func (a *App) RunService() {
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	// HTTP старт
	httpSrv := httpserver.CreateServer(a.Cfg.HttpServer, a.Router)
	go func() {
		if err := httpSrv.ListenAndServe(); err != nil {
			a.Log.Error("failed to start http-server")
		}
	}()
	// grpc старт
	grpcSrv, err := grpcserver.CreateServer(
		a.Cfg.GRPCServer,
	)
	if err != nil {
		a.Log.Error("failed to create grpc-server")
	}

	registerHandlers(
		grpcSrv.Server(),
		a.grpcHandlers,
	)

	go func() {
		if err := grpcSrv.Serve(); err != nil {
			a.Log.Error(err.Error())
		}
	}()
	a.Log.Info("server started")
	<-done
	a.Log.Info("stopping server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// http stop
	if err := httpSrv.Shutdown(ctx); err != nil {
		a.Log.Error("failed to stop server", slog.Attr{
			Key:   "error",
			Value: slog.StringValue(err.Error()),
		})
	}
	// gRPC стоп
	stopped := make(chan struct{})

	go func() {
		grpcSrv.GracefulStop()
		close(stopped)
	}()
	select {
	case <-stopped:
		a.Log.Info("grpc stopped gracefully")
	case <-ctx.Done():
		a.Log.Warn("grpc forced stop")
		grpcSrv.Server().Stop() // hard stop
	}

	a.Log.Info("server stopped")

	a.Shutdown()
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

// Закрыть вшешние соединения
func (a *App) Shutdown() {

}
