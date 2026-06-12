package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateServer(cfg HttpServer, router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:         cfg.Host + ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}
}
