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

// observeHealth is called only by the sampling loop. Never send host identifiers.
func observeHealth(ctx context.Context, n notification.Notifier) func(service.Snapshot) {
	if n == nil {
		return func(service.Snapshot) {}
	}
	queue := make(chan notification.Event, 16)
	go func() {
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
	return func(s service.Snapshot) {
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
}
