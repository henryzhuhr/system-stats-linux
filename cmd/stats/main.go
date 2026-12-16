package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"system-stats-linux/internal/config"
	"system-stats-linux/internal/server"
	"system-stats-linux/internal/service"
	"system-stats-linux/internal/svc"
	logpkg "system-stats-linux/pkg/logger"
	"system-stats-linux/pkg/logger/adapter"
)

// buildVersion 由镜像构建时从 VERSION 注入。
var buildVersion = "dev"

const (
	// exitFailure 是启动或运行失败时进程的退出码。
	exitFailure = 1
	// shutdownTimeout 是优雅停机时等待在途请求完成的最长时间。
	shutdownTimeout = 5 * time.Second
)

func main() {
	os.Exit(start(os.Args[1:]))
}

// start 在创建日志器前处理参数，确保帮助命令不依赖后续初始化。
func start(args []string) int {
	c, err := config.Load(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("startup or shutdown failed", "error", err)
		return exitFailure
	}
	logger, closeLogger, err := logpkg.New(logpkg.Config{AddSource: true})
	if err != nil {
		slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("startup or shutdown failed", "error", err)
		return exitFailure
	}
	defer func() {
		if err := closeLogger(); err != nil {
			slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("flush logger", "error", err)
		}
	}()
	slog.SetDefault(logger)
	// Gin 的诊断钩子是进程全局变量，仅在入口初始化时显式绑定。
	ginLog := adapter.NewGin(logger)
	gin.DebugPrintFunc = ginLog.DebugPrint
	gin.DebugPrintRouteFunc = ginLog.DebugPrintRoute
	gin.DefaultWriter = ginLog.Writer()
	gin.DefaultErrorWriter = ginLog.ErrorWriter()
	if err := run(c, logger); err != nil {
		logger.Error("startup or shutdown failed", "error", err)
		return exitFailure
	}
	return 0
}

func run(c config.Config, logger *slog.Logger) error {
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
	svcCtx := &svc.ServiceContext{Logger: logger, Monitor: m}
	srv, err := server.NewHTTP(c.Listen, svcCtx)
	if err != nil {
		return err
	}
	listener, err := srv.Listen()
	if err != nil {
		return err
	}
	defer func() { _ = listener.Close() }()
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	logger.Info("listening", "version", buildVersion, "address", listener.Addr().String())
	observe, stopObserve := observeHealth(ctx, notifier)
	defer stopObserve()
	publish := func() {
		if s, ok := m.Latest(); ok {
			observe(s)
		}
	}
	publish()
	ticker := time.NewTicker(c.Interval)
	defer ticker.Stop()
	var serveErr error
	served := false
loop:
	for {
		select {
		case <-ticker.C:
			m.Sample()
			publish()
		case serveErr = <-done:
			served = true
			break loop
		case <-ctx.Done():
			break loop
		}
	}
	deadline, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	shutdownErr := srv.Shutdown(deadline)
	if !served {
		serveErr = <-done
	}
	return errors.Join(serveErr, shutdownErr)
}
