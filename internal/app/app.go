package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ten-hours-ayaya/clean-skelet/config"
	"github.com/ten-hours-ayaya/clean-skelet/internal/controller/restapi"
	"github.com/ten-hours-ayaya/clean-skelet/pkg/httpserver"
	"github.com/ten-hours-ayaya/clean-skelet/pkg/logger"
)

func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	// init db
	// defer db.Close()

	// init useCases

	// HTTP server
	httpServer := httpserver.New(l, cfg.HTTP)
	restapi.NewRouter(httpServer.App, cfg, l)

	// Start server
	httpServer.Start()

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		l.Info("app - Run - signal: %s", s.String())
	case err := <-httpServer.Notify():
		l.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	}

	// Shutdown
	err := httpServer.Shutdown()
	if err != nil {
		l.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}
}
