package server

import (
	"log/slog"
	"net/http"
	"time"
)

func NewLoggerMiddleware(logger *slog.Logger, origin string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			duration := time.Since(start)
			logger.Info(
				"request",
				"method", r.Method,
				"path", r.URL,
				"query", r.URL.Query(),
				"duration", duration,
				"remote_address", origin+r.URL.RequestURI(),
				"user_agent", r.UserAgent(),
			)
		})
	}
}

func NewPanicMiddleware(logger *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("Panic", "error", err)
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
