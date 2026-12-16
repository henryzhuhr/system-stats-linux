package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"sort"
	"strings"

	"system-stats-linux/internal/notification"
	"system-stats-linux/internal/service"
)

// notificationQueueSize 是待发送通知队列的容量，队列满时新通知会被丢弃。
const notificationQueueSize = 16

func configuredNotifier() (notification.Notifier, error) {
	switch os.Getenv("STATS_BARK_ENABLED") {
	case "", "false":
		return nil, nil
	case "true":
		return notification.NewBark(os.Getenv("STATS_BARK_SERVER"), os.Getenv("STATS_BARK_DEVICE_KEY"))
	default:
		return nil, errors.New("STATS_BARK_ENABLED must be true or false")
	}
}

// observeHealth 只在采样循环中调用，不发送主机标识。返回的 publish 提交最新快照，
// stop 取消并等待通知发送协程退出，需在关闭日志器前调用。
func observeHealth(ctx context.Context, n notification.Notifier) (func(service.Snapshot), func()) {
	if n == nil {
		return func(service.Snapshot) {}, func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	queue := make(chan notification.Event, notificationQueueSize)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case event := <-queue:
				if err := n.Notify(ctx, event); err != nil && ctx.Err() == nil {
					slog.Warn("notification failed")
				}
			}
		}
	}()
	previous := ""
	first := true
	publish := func(s service.Snapshot) {
		var failed []string
		for name, status := range s.Modules {
			if status.State != "ok" {
				failed = append(failed, name)
			}
		}
		sort.Strings(failed)
		current := strings.Join(failed, ", ")
		if !first && current == previous {
			return
		}
		body := "监控已启动，采集正常"
		if current != "" {
			body = "采集异常：" + current
		} else if !first {
			body = "采集已恢复正常"
		}
		select {
		case queue <- notification.Event{Title: "system-stats-linux", Body: body}:
			first = false
			previous = current
		default:
			slog.Warn("notification queue full")
		}
	}
	stop := func() {
		cancel()
		<-done
	}
	return publish, stop
}
