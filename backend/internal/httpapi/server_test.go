package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/compute"
	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/config"
	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/scene"
)

func TestHealthAndAuthBoundary(t *testing.T) {
	computeSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
			return
		}
		if r.Header.Get("X-Compute-Token") != "compute-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(scene.Scene{
			Resolution: 4,
			Frequency:  1,
			Phase:      0,
			PointCount: 64,
			ValueMin:   -1,
			ValueMax:   1,
			Points:     makePoints(64),
		})
	}))
	defer computeSrv.Close()

	dir := t.TempDir()
	cfg := config.Config{
		HTTPAddr:       "127.0.0.1:0",
		CORSOrigins:    []string{"http://localhost:3000"},
		APIToken:       "api-secret",
		ComputeURL:     computeSrv.URL,
		ComputeToken:   "compute-secret",
		ComputeTimeout: 2 * time.Second,
		DataDir:        dir,
		MaxBodyBytes:   16 << 10,
	}
	api := New(cfg, scene.NewStore(dir), compute.NewClient(cfg.ComputeURL, cfg.ComputeToken, cfg.ComputeTimeout), slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv := httptest.NewServer(api.Handler())
	defer srv.Close()

	res, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("health status %d", res.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/compute", bytes.NewBufferString(`{"resolution":4,"frequency":1,"phase":0}`))
	req.Header.Set("Content-Type", "application/json")
	unauth, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer unauth.Body.Close()
	if unauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", unauth.StatusCode)
	}

	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/v1/compute", bytes.NewBufferString(`{"resolution":4,"frequency":1,"phase":0}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer api-secret")
	ok, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer ok.Body.Close()
	if ok.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(ok.Body)
		t.Fatalf("compute status %d body %s", ok.StatusCode, body)
	}

	sceneRes, err := http.Get(srv.URL + "/v1/scene")
	if err != nil {
		t.Fatal(err)
	}
	defer sceneRes.Body.Close()
	if sceneRes.StatusCode != http.StatusOK {
		t.Fatalf("scene status %d", sceneRes.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(dir, "scene.json")); err != nil {
		t.Fatal(err)
	}
}

func TestCORSAllowlist(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		CORSOrigins:    []string{"http://localhost:3000"},
		APIToken:       "api-secret",
		ComputeURL:     "http://127.0.0.1:9",
		ComputeToken:   "compute-secret",
		ComputeTimeout: time.Second,
		DataDir:        dir,
		MaxBodyBytes:   16 << 10,
	}
	api := New(cfg, scene.NewStore(dir), compute.NewClient(cfg.ComputeURL, cfg.ComputeToken, cfg.ComputeTimeout), slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv := httptest.NewServer(api.Handler())
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/healthz", nil)
	req.Header.Set("Origin", "http://evil.example")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if got := res.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("reflected disallowed origin %q", got)
	}

	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/healthz", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if got := res.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("allowed origin missing, got %q", got)
	}
}

func makePoints(n int) []scene.Point {
	out := make([]scene.Point, n)
	for i := range out {
		out[i] = scene.Point{X: 0, Y: 0, Z: 0, Value: 0}
	}
	return out
}
