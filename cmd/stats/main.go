package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"system-stats-linux/internal/config"
	"system-stats-linux/internal/server/http/router"
	"system-stats-linux/internal/service"
	"time"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil && !errors.Is(err, flag.ErrHelp) {
		slog.Error("startup or shutdown failed", "error", err)
		os.Exit(1)
	}
}
func run() error {
	c, err := config.Load(os.Args[1:])
	if err != nil {
		return err
	}
	notifier, err := configuredNotifier()
	if err != nil {
		return err
	}
	m, err := service.New(c.Root, c.Interval, c.Retention, c.Modules, c.Exclude)
	if err != nil {
		return err
	}
	if _, err := os.Stat(c.Root + "/proc/stat"); err != nil {
		return errors.New("missing host procfs")
	}
	m.Sample()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ln, err := net.Listen("tcp", c.Listen)
	if err != nil {
		return err
	}
	srv := http.Server{Handler: router.New(m), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	slog.Info("listening", "address", c.Listen)
	observe := observeHealth(ctx, notifier)
	publish := func() {
		if s, ok := m.Latest(); ok {
			observe(s)
		}
	}
	publish()
	ticker := time.NewTicker(c.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.Sample()
			publish()
		case err := <-done:
			return err
		case <-ctx.Done():
			deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			return srv.Shutdown(deadline)
		}
	}
}
