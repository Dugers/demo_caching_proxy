package server

import (
	"encoding/json"
	"net/http"
)

func (s *Server) NewHandle(origin string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		reqURL := origin + r.URL.RequestURI()
		logger := s.logger.With("url", reqURL)

		message, cacheStatus, err := s.getMessage(r, reqURL, logger)
		if err != nil {
			s.writeError(w, err)
			return
		}

		message.Headers["X-Cache"] = []string{cacheStatus}

		if err := s.WriteResponse(w, message); err != nil {
			logger.Error("Error writing response", "error", err)
		}
	}
}

func (s *Server) ClearHandler(w http.ResponseWriter, r *http.Request) {
	if err := s.cacheService.Clear(); err != nil {
		s.writeInternal(w)
	}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": "cleared",
	})
}

func (s *Server) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}
