package main

import (
	"context"
	"system-stats-linux/internal/notification"
	"system-stats-linux/internal/service"
	"testing"
	"time"
)

type sink chan string

func (s sink) Notify(ctx context.Context, e notification.Event) error {
	select {
	case s <- e.Body:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func TestHealthChanges(t *testing.T) {
	out := make(sink)
	observe := observeHealth(t.Context(), out)
	for _, state := range []string{"ok", "ok", "error", "timeout", "ok"} {
		observe(service.Snapshot{Modules: map[string]service.Status{"cpu": {State: state}}})
	}
	for _, want := range []string{"监控已启动，采集正常", "采集异常：cpu", "采集已恢复正常"} {
		select {
		case got := <-out:
			if got != want {
				t.Fatal(got)
			}
		case <-time.After(time.Second):
			t.Fatal("missing message")
		}
	}
}
func TestOptIn(t *testing.T) {
	t.Setenv("STATS_BARK_ENABLED", "")
	t.Setenv("STATS_BARK_DEVICE_KEY", "")
	if n, e := configuredNotifier(); n != nil || e != nil {
		t.Fatal("unexpected opt-in")
	}
	t.Setenv("STATS_BARK_ENABLED", "true")
	if _, e := configuredNotifier(); e == nil {
		t.Fatal("missing key accepted")
	}
}
