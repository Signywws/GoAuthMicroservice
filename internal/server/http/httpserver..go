package server

import (
	"authservice/internal/config"
	"context"
	"log"
	"net/http"
)

type HttpServer struct {
	httpserver *http.Server
}

func NewHttpServer(cfg *config.Config, handler http.Handler) *HttpServer {
	return &HttpServer{
		httpserver: &http.Server{
			Addr:    cfg.HTTPAddr,
			Handler: handler,
		},
	}
}

func (s *HttpServer) Run(ctx context.Context) error {
	errCh := make(chan error)
	go func() {
		log.Println("Server started")
		if err := s.httpserver.ListenAndServe(); err != nil {
			errCh <- err
			return
		}

	}()

	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		return err
	}
}
