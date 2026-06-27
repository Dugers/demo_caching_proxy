package server

import (
	"encoding/json"
	"net/http"
)

func (s *Server) NewHandle(origin string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqURL := origin + r.URL.RequestURI()
		logger := s.logger.With("url", reqURL)

		message, status, err := s.getMessage(r, reqURL, logger)
		if err != nil {
			writeError(w, err)
			return
		}

		logger.Info("cache "+string(status), "method", r.Method)
		message.Headers["X-Cache"] = []string{string(status)}

		if err := s.WriteResponse(w, message); err != nil {
			logger.Error("Error writing response", "error", err)
		}
	}
}

func (s *Server) ClearHandler(w http.ResponseWriter, r *http.Request) {
	if err := s.cacheService.Clear(); err != nil {
		s.logger.Error("Error clearing cache", "error", err)
		writeInternal(w)
		return
	}

	s.logger.Info("cache cleared")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "cleared"})
}

func (s *Server) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
