package main

import (
	"brain-sucker-web/internal/cache"
	"brain-sucker-web/internal/config"
	"brain-sucker-web/internal/gitlab"
	"brain-sucker-web/internal/server"
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	log := config.Logger(cfg.LogLevel)
	gl := gitlab.New(cfg.GitLabBaseURL, cfg.GitLabToken, cfg.RequestTimeout)
	mgr := cache.New(gl, cfg.DataProjectID, cfg.DataBranch, cfg.ReadmeMaxSizeBytes, cfg.RefreshInterval, log)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	rctx, cancel := context.WithTimeout(ctx, cfg.RequestTimeout)
	err = mgr.Refresh(rctx, true)
	cancel()
	if err != nil && cfg.InitialLoadRequired {
		log.Error("initial cache refresh failed", "error", err)
		os.Exit(1)
	}
	mgr.Start(ctx)
	srv := &http.Server{Addr: ":" + cfg.HTTPPort, Handler: server.New(mgr, cfg.AdminToken, cfg.CORSAllowedOrigins).Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		log.Info("brain sucker listening", "port", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	sd, _ := context.WithTimeout(context.Background(), 10*time.Second)
	_ = srv.Shutdown(sd)
}
