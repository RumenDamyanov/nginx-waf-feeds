package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/RumenDamyanov/nginx-waf-feeds/internal/config"
	"github.com/RumenDamyanov/nginx-waf-feeds/internal/feed"
	"github.com/RumenDamyanov/nginx-waf-feeds/internal/scheduler"
	"github.com/RumenDamyanov/nginx-waf-feeds/internal/server"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

func main() {
	configPath := flag.String("config", "/etc/nginx-waf-feeds/config.yaml", "Path to configuration file")
	once := flag.Bool("once", false, "Run all feeds once and exit")
	showVersion := flag.Bool("version", false, "Show version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("nginx-waf-feeds %s (built %s)\n", version, buildTime)
		os.Exit(0)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	logger := setupLogger(cfg.General.LogLevel, cfg.General.LogFormat)

	logger.Info("starting nginx-waf-feeds",
		"version", version,
		"config", *configPath,
		"feeds", len(cfg.Feeds),
	)

	client := feed.NewClient(logger)
	writer := feed.NewWriter(cfg.General.ListsDir, logger)

	if *once {
		if err := runOnce(cfg, client, writer, logger); err != nil {
			logger.Error("run failed", "error", err)
			os.Exit(1)
		}
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sched := scheduler.New(cfg, client, writer, logger)
	if err := sched.Start(ctx); err != nil {
		logger.Error("scheduler start failed", "error", err)
		os.Exit(1)
	}

	if cfg.Server.Enabled {
		srv := server.New(cfg.Server.Listen, version, logger)
		if err := srv.Start(); err != nil {
			logger.Error("health server failed", "error", err)
			os.Exit(1)
		}
		defer srv.Shutdown(context.Background())
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)

	for {
		sig := <-sigCh
		switch sig {
		case syscall.SIGHUP:
			logger.Info("received SIGHUP, reloading config")
			newCfg, err := config.Load(*configPath)
			if err != nil {
				logger.Error("config reload failed", "error", err)
				continue
			}
			sched.Stop()
			cfg = newCfg
			sched = scheduler.New(cfg, client, writer, logger)
			if err := sched.Start(ctx); err != nil {
				logger.Error("scheduler restart failed", "error", err)
				os.Exit(1)
			}
		case syscall.SIGTERM, syscall.SIGINT:
			logger.Info("shutting down")
			sched.Stop()
			return
		}
	}
}

func runOnce(cfg *config.Config, client *feed.Client, writer *feed.Writer, logger *slog.Logger) error {
	var lastErr error
	for _, f := range cfg.Feeds {
		logger.Info("processing feed", "name", f.Name, "url", f.URL)
		ips, err := client.Fetch(context.Background(), f)
		if err != nil {
			logger.Error("fetch failed", "feed", f.Name, "error", err)
			lastErr = err
			continue
		}
		if err := writer.Write(f, ips); err != nil {
			logger.Error("write failed", "feed", f.Name, "error", err)
			lastErr = err
			continue
		}
		logger.Info("feed updated", "name", f.Name, "ips", len(ips))
	}
	if lastErr != nil {
		return fmt.Errorf("one or more feeds failed")
	}
	if cfg.General.ReloadCommand != "" {
		if err := feed.ReloadNginx(cfg.General.ReloadCommand, logger); err != nil {
			return err
		}
	}
	return nil
}

func setupLogger(level, format string) *slog.Logger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: lvl}

	var handler slog.Handler
	if format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}
