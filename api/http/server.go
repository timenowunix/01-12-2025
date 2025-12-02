package http

import (
	"context"
	"net/http"
	"time"
	"wm-01-12/internal/config"
)

type Server struct {
	httpServer *http.Server
}

func NewServer(handler http.Handler, addr string, cfg *config.Config) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:              addr,
			Handler:           handler,
			ReadTimeout:       time.Duration(cfg.HTTP.ReadTimeoutSeconds) * time.Second,
			ReadHeaderTimeout: time.Duration(cfg.HTTP.ReadHeaderTimeoutSeconds) * time.Second,
			WriteTimeout:      time.Duration(cfg.HTTP.WriteTimeoutSeconds) * time.Second,
			IdleTimeout:       time.Duration(cfg.HTTP.IdleTimeoutSeconds) * time.Second,
		},
	}
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
