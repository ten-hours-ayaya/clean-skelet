package httpserver

import (
	"context"
	"net"

	"github.com/gofiber/fiber/v3"
	"github.com/ten-hours-ayaya/clean-skelet/config"
	"github.com/ten-hours-ayaya/clean-skelet/pkg/logger"
)

const defaultAddr = ":80"

type Server struct {
	ctx context.Context
	App *fiber.App

	notify chan error

	address string

	logger logger.Interface
}

func New(l logger.Interface, cfg config.HTTP) *Server {
	ctx := context.Background()
	s := &Server{
		ctx:     ctx,
		App:     fiber.New(),
		notify:  make(chan error, 1),
		address: net.JoinHostPort("", cfg.Port),
		logger:  l,
	}

	return s
}

func (s *Server) Start() {
	err := s.App.Listen(s.address)
	if err != nil {
		s.notify <- err
		close(s.notify)
		s.logger.Error("restapi server - Server - Not started")
	}
	s.logger.Info("restapi server - Server - Started")
}

func (s *Server) Notify() <-chan error {
	return s.notify
}

func (s *Server) Shutdown() error {
	return s.App.Shutdown()
}
