package server

import (
	"bytes"
	"caching_proxy/internal/domain"
	"context"
	"fmt"
	"net/http"
	"time"
)

func (s *Server) DoRequest(ctx context.Context, reqSnap *domain.ResponseSnapshot) (*domain.ResponseSnapshot, error) {
	reqCtx, cancel := context.WithTimeout(
		ctx,
		5*time.Second,
	)
	defer cancel()
	req, err := http.NewRequestWithContext(
		reqCtx,
		reqSnap.Method,
		reqSnap.URL,
		bytes.NewReader(reqSnap.Body),
	)

	for k, v := range reqSnap.Headers {
		req.Header[k] = append([]string(nil), v...)
	}

	if err != nil {
		if ctx.Err() != nil {
			return nil, nil
		}
		return nil, err
	}

	resp, err := s.client.Do(req)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	return domain.NewSnapFromResponse(resp, reqSnap.Method, reqSnap.URL)
}

func (s *Server) MethodIsCacheable(method string) bool {
	return method == http.MethodGet || method == http.MethodHead
}

func (s *Server) WriteResponse(w http.ResponseWriter, snap *domain.ResponseSnapshot) error {
	for k, v := range snap.Headers {
		w.Header()[k] = append([]string(nil), v...)
	}
	w.WriteHeader(snap.Status)

	_, err := w.Write(snap.Body)
	return err
}

func (s *Server) WriteInternal(w http.ResponseWriter, err error) {
	http.Error(w, fmt.Sprintf("error: %v", err), http.StatusInternalServerError)
}

func (s *Server) WriteBadGateway(w http.ResponseWriter, err error) {
	http.Error(w, fmt.Sprintf("bad gateway: %v", err), http.StatusBadGateway)
}

func (s *Server) NewHandle(origin string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		var cache, respSnap, snap *domain.ResponseSnapshot
		reqUrl := origin + r.URL.RequestURI()
		logger := s.logger.With("url", reqUrl)

		if s.MethodIsCacheable(r.Method) {
			var err error
			logger.Debug("Start reading cache")
			if cache, err = s.cacheService.Get(reqUrl, r.Method); err != nil {
				logger.Error("Error while reading cache", "error", err)
			}
			logger.Debug("Cache read successfully")
			snap = cache
		}
		if cache == nil {
			reqSnap, err := domain.NewSnapFromRequest(r, reqUrl)

			if err != nil {
				logger.Error("Error while creating request object", "error", err)
				s.WriteBadGateway(w, err)
				return
			}

			reqSnap.ClearHopByHop()
			reqSnap.Headers["Accept-Encoding"] = []string{"identity"}

			logger.Debug("Start doing request")
			if respSnap, err = s.DoRequest(r.Context(), reqSnap); err != nil {
				logger.Error("Error doing request", "error", err)
				s.WriteInternal(w, err)
				return
			}
			if respSnap == nil {
				logger.Error("Origin server doesn't response")
				s.WriteBadGateway(w, fmt.Errorf("origin unavailable"))
				return
			}
			logger.Debug("Request done successfully")

			if s.MethodIsCacheable(r.Method) {
				logger.Debug("Start writing cache")
				if err = s.cacheService.Set(*respSnap); err != nil {
					logger.Error("Error setting cache", "error", err)
				} else {
					logger.Debug("Cache set successfully")
				}
			}
			snap = respSnap
		}

		if snap == nil {
			logger.Error("Unexpected error, request was not processed")
			s.WriteInternal(w, fmt.Errorf("request was not processed"))
			return
		}

		if cache != nil {
			snap.Headers["X-Cache"] = []string{"HIT"}
		} else {
			snap.Headers["X-Cache"] = []string{"MISS"}
		}

		if err := s.WriteResponse(w, snap); err != nil {
			logger.Error("Error writing response", "error", err)
		}
	}
}
