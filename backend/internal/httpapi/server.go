package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/auth"
	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/compute"
	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/config"
	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/scene"
)

type Server struct {
	cfg     config.Config
	store   *scene.Store
	compute *compute.Client
	log     *slog.Logger
	limit   *ipLimiter
	origins map[string]struct{}
}

func New(cfg config.Config, store *scene.Store, client *compute.Client, logger *slog.Logger) *Server {
	origins := make(map[string]struct{}, len(cfg.CORSOrigins))
	for _, origin := range cfg.CORSOrigins {
		origins[origin] = struct{}{}
	}
	return &Server{
		cfg:     cfg,
		store:   store,
		compute: client,
		log:     logger,
		limit:   newIPLimiter(30, time.Minute),
		origins: origins,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("GET /v1/meta", s.handleMeta)
	mux.HandleFunc("GET /v1/scene", s.handleGetScene)
	mux.HandleFunc("POST /v1/compute", s.handleCompute)
	mux.HandleFunc("OPTIONS /v1/compute", s.handleOptions)
	mux.HandleFunc("OPTIONS /v1/scene", s.handleOptions)
	mux.HandleFunc("OPTIONS /v1/meta", s.handleOptions)
	return s.wrap(mux)
}

func (s *Server) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := newRequestID()
		w.Header().Set("X-Request-Id", requestID)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		s.applyCORS(w, r)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, requestID)))
	})
}

func (s *Server) applyCORS(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return
	}
	if _, ok := s.origins[origin]; !ok {
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Vary", "Origin")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-Id")
	w.Header().Set("Access-Control-Max-Age", "600")
}

func (s *Server) handleOptions(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.compute.Health(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "COMPUTE_UNAVAILABLE", "compute service is not ready", requestID(r))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":    "Blank-App-Codebase",
		"locales": []string{"en", "zh-TW"},
		"compute": map[string]any{
			"resolutionMin": scene.MinResolution,
			"resolutionMax": scene.MaxResolution,
			"frequencyMin":  scene.MinFrequency,
			"frequencyMax":  scene.MaxFrequency,
		},
	})
}

func (s *Server) handleGetScene(w http.ResponseWriter, r *http.Request) {
	id := requestID(r)
	if !auth.BearerOK(r, s.cfg.APIToken) {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing or invalid API token", id)
		return
	}
	current, ok := s.store.Get()
	if !ok {
		writeError(w, http.StatusNotFound, "SCENE_EMPTY", "no scene has been computed yet", id)
		return
	}
	writeJSON(w, http.StatusOK, current)
}

func (s *Server) handleCompute(w http.ResponseWriter, r *http.Request) {
	id := requestID(r)
	if !s.limit.allow(clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "too many compute requests", id)
		return
	}
	if !auth.BearerOK(r, s.cfg.APIToken) {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing or invalid API token", id)
		return
	}
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(strings.ToLower(ct), "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json", id)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxBodyBytes)
	defer r.Body.Close()
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "request body exceeds 16 KiB", id)
			return
		}
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "body could not be read", id)
		return
	}

	var in scene.FieldInput
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "body must be JSON with resolution, frequency, and phase", id)
		return
	}
	if dec.More() {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "body must contain a single JSON object", id)
		return
	}
	if err := scene.ValidateInput(in); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_COMPUTE_INPUT", "compute input is outside the allowed range", id)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.ComputeTimeout)
	defer cancel()
	result, err := s.compute.Compute(ctx, compute.FieldRequest{
		Resolution: in.Resolution,
		Frequency:  in.Frequency,
		Phase:      in.Phase,
	})
	if err != nil {
		s.log.Error("compute failed", "requestId", id, "err", err.Error())
		if strings.Contains(err.Error(), "RESOLUTION_OUT_OF_RANGE") ||
			strings.Contains(err.Error(), "FREQUENCY_OUT_OF_RANGE") ||
			strings.Contains(err.Error(), "PHASE_NOT_FINITE") {
			writeError(w, http.StatusBadRequest, "INVALID_COMPUTE_INPUT", "compute input is outside the allowed range", id)
			return
		}
		writeError(w, http.StatusBadGateway, "COMPUTE_FAILED", "compute service could not complete the request", id)
		return
	}
	if err := s.store.Put(result); err != nil {
		s.log.Error("store scene", "requestId", id, "err", err.Error())
		writeError(w, http.StatusInternalServerError, "STORE_FAILED", "scene could not be stored", id)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type requestIDKey struct{}

func requestID(r *http.Request) string {
	if value, ok := r.Context().Value(requestIDKey{}).(string); ok {
		return value
	}
	return ""
}

func newRequestID() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(buf[:])
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type ipLimiter struct {
	mu     sync.Mutex
	window time.Duration
	max    int
	hits   map[string][]time.Time
}

func newIPLimiter(max int, window time.Duration) *ipLimiter {
	return &ipLimiter{window: window, max: max, hits: make(map[string][]time.Time)}
}

func (l *ipLimiter) allow(ip string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := now.Add(-l.window)
	kept := l.hits[ip][:0]
	for _, ts := range l.hits[ip] {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) == 0 {
		delete(l.hits, ip)
	}
	if len(kept) >= l.max {
		l.hits[ip] = kept
		return false
	}
	l.hits[ip] = append(kept, now)
	if len(l.hits) > 4096 {
		l.evictLocked(cutoff)
	}
	return true
}

func (l *ipLimiter) evictLocked(cutoff time.Time) {
	for ip, stamps := range l.hits {
		alive := stamps[:0]
		for _, ts := range stamps {
			if ts.After(cutoff) {
				alive = append(alive, ts)
			}
		}
		if len(alive) == 0 {
			delete(l.hits, ip)
			continue
		}
		l.hits[ip] = alive
	}
}
