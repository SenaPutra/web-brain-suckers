package config

import (
	"errors"
	"log/slog"
	"os"
	"strings"
	"time"
)

type Config struct {
	GitLabBaseURL, GitLabToken, DataProjectID, DataBranch, HTTPPort, LogLevel, AdminToken string
	RefreshInterval, RequestTimeout                                                       time.Duration
	InitialLoadRequired                                                                   bool
	CORSAllowedOrigins                                                                    []string
	ReadmeMaxSizeBytes                                                                    int64
}

func Load() (Config, error) {
	c := Config{GitLabBaseURL: os.Getenv("GITLAB_BASE_URL"), GitLabToken: os.Getenv("GITLAB_TOKEN"), DataProjectID: os.Getenv("BRAIN_SUCKER_DATA_PROJECT_ID"), DataBranch: get("BRAIN_SUCKER_DATA_BRANCH", "main"), HTTPPort: get("HTTP_PORT", "8080"), LogLevel: get("LOG_LEVEL", "info"), InitialLoadRequired: get("CACHE_INITIAL_LOAD_REQUIRED", "true") != "false", AdminToken: os.Getenv("BRAIN_SUCKER_ADMIN_TOKEN"), ReadmeMaxSizeBytes: 2097152}
	c.RefreshInterval = dur("CACHE_REFRESH_INTERVAL", time.Minute)
	c.RequestTimeout = dur("CACHE_REQUEST_TIMEOUT", 30*time.Second)
	cors := get("CORS_ALLOWED_ORIGINS", "http://localhost:5173")
	c.CORSAllowedOrigins = strings.Split(cors, ",")
	if c.GitLabBaseURL == "" || c.GitLabToken == "" || c.DataProjectID == "" {
		return c, errors.New("GITLAB_BASE_URL, GITLAB_TOKEN and BRAIN_SUCKER_DATA_PROJECT_ID are required")
	}
	return c, nil
}
func get(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func dur(k string, d time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		if x, e := time.ParseDuration(v); e == nil {
			return x
		}
	}
	return d
}
func Logger(level string) *slog.Logger {
	var l slog.Level
	_ = l.UnmarshalText([]byte(level))
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}
