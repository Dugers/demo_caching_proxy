package server

import (
	"caching_proxy/internal/client"
	"caching_proxy/internal/domain"
	"encoding/json"
	"errors"
	"net/http"
)

func (s *Server) WriteResponse(w http.ResponseWriter, message *domain.HTTPMessage) error {
	for k, v := range message.Headers {
		w.Header()[k] = append([]string(nil), v...)
	}
	w.WriteHeader(message.Status)

	_, err := w.Write(message.Body)
	return err
}

func (s *Server) writeError(w http.ResponseWriter, err error) {
	if errors.Is(err, client.ErrBadGateway) {
		s.writeBadGateway(w)
		return
	} else if errors.Is(err, client.ErrTimeout) {
		s.writeTimeout(w)
		return
	}
	s.writeInternal(w)
}

func (s *Server) writeJSONError(w http.ResponseWriter, err string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": err,
	})
}

func (s *Server) writeInternal(w http.ResponseWriter) {
	s.writeJSONError(w, "internal_error", http.StatusInternalServerError)
}

func (s *Server) writeBadGateway(w http.ResponseWriter) {
	s.writeJSONError(w, "bad_gateway", http.StatusBadGateway)
}

func (s *Server) writeTimeout(w http.ResponseWriter) {
	s.writeJSONError(w, "gateway_timeout", http.StatusGatewayTimeout)
}
