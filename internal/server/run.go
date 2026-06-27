package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const shutdownTimeout = 5 * time.Second

type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, m ...Middleware) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

func (s *Server) SetupServer(origin string, port int) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.NewHandle(origin))
	mux.HandleFunc("DELETE /__cache", s.ClearHandler)
	mux.HandleFunc("GET /__health", s.Health)

	handler := Chain(
		mux,
		NewLoggerMiddleware(s.logger),
		NewPanicMiddleware(s.logger),
	)

	return &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: handler,
	}
}

func (s *Server) Run(origin string, port int, ttl time.Duration) error {
	s.logger.Info("Starting proxy server", "origin", origin, "port", port, "ttl", ttl)

	server := s.SetupServer(origin, port)

	errCh := make(chan error, 1)
	sigCh := make(chan os.Signal, 1)

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	s.logger.Info("Server started")

	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case err := <-errCh:
		return err
	case <-sigCh:
		s.logger.Info("Stopping server...")
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			return err
		}
		s.logger.Info("Server stopped successfully")
	}

	return nil
}
