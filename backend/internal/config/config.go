package config

import (
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr       string
	CORSOrigins    []string
	APIToken       string
	ComputeURL     string
	ComputeToken   string
	ComputeTimeout time.Duration
	DataDir        string
	MaxBodyBytes   int64
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:       getenv("HTTP_ADDR", "127.0.0.1:8080"),
		CORSOrigins:    splitCSV(getenv("CORS_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000")),
		APIToken:       os.Getenv("APP_API_TOKEN"),
		ComputeURL:     strings.TrimRight(getenv("COMPUTE_URL", "http://127.0.0.1:8090"), "/"),
		ComputeToken:   os.Getenv("COMPUTE_TOKEN"),
		ComputeTimeout: 5 * time.Second,
		DataDir:        getenv("DATA_DIR", "./data"),
		MaxBodyBytes:   16 << 10,
	}
	if cfg.APIToken == "" {
		return Config{}, fmt.Errorf("APP_API_TOKEN is required")
	}
	if cfg.ComputeToken == "" {
		return Config{}, fmt.Errorf("COMPUTE_TOKEN is required")
	}
	if err := requireLoopbackAddr(cfg.HTTPAddr); err != nil {
		return Config{}, fmt.Errorf("HTTP_ADDR: %w", err)
	}
	if !strings.HasPrefix(cfg.ComputeURL, "http://127.0.0.1:") && !strings.HasPrefix(cfg.ComputeURL, "http://[::1]:") {
		return Config{}, fmt.Errorf("COMPUTE_URL must target loopback HTTP")
	}
	return cfg, nil
}

func requireLoopbackAddr(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("must be host:port")
	}
	if port == "" {
		return fmt.Errorf("port is required")
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("must bind a loopback address")
	}
	return nil
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}
