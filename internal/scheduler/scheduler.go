package scheduler

import (
	"context"
	"log/slog"
	"sync"

	"github.com/robfig/cron/v3"

	"github.com/RumenDamyanov/nginx-waf-feeds/internal/config"
	"github.com/RumenDamyanov/nginx-waf-feeds/internal/feed"
)

// Scheduler manages cron jobs for feed updates.
type Scheduler struct {
	cfg    *config.Config
	client *feed.Client
	writer *feed.Writer
	logger *slog.Logger
	cron   *cron.Cron
	mu     sync.Mutex
}

// New creates a new scheduler.
func New(cfg *config.Config, client *feed.Client, writer *feed.Writer, logger *slog.Logger) *Scheduler {
	return &Scheduler{
		cfg:    cfg,
		client: client,
		writer: writer,
		logger: logger,
	}
}

// Start initializes and starts all cron jobs.
func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.cron = cron.New(cron.WithLogger(cron.VerbosePrintfLogger(slog.NewLogLogger(s.logger.Handler(), slog.LevelDebug))))

	for _, f := range s.cfg.Feeds {
		f := f // capture loop variable
		_, err := s.cron.AddFunc(f.Schedule, func() {
			s.processFeed(ctx, f)
		})
		if err != nil {
			return err
		}
		s.logger.Info("scheduled feed", "name", f.Name, "schedule", f.Schedule)
	}

	s.cron.Start()
	s.logger.Info("scheduler started", "jobs", len(s.cfg.Feeds))
	return nil
}

// Stop gracefully stops the scheduler.
func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cron != nil {
		ctx := s.cron.Stop()
		<-ctx.Done()
		s.logger.Info("scheduler stopped")
	}
}

func (s *Scheduler) processFeed(ctx context.Context, f config.FeedConfig) {
	s.logger.Info("processing feed", "name", f.Name)

	ips, err := s.client.Fetch(ctx, f)
	if err != nil {
		s.logger.Error("fetch failed", "feed", f.Name, "error", err)
		return
	}

	if err := s.writer.Write(f, ips); err != nil {
		s.logger.Error("write failed", "feed", f.Name, "error", err)
		return
	}

	s.logger.Info("feed updated", "name", f.Name, "entries", len(ips))

	if s.cfg.General.ReloadCommand != "" {
		if err := feed.ReloadNginx(s.cfg.General.ReloadCommand, s.logger); err != nil {
			s.logger.Error("nginx reload failed", "error", err)
		}
	}
}
