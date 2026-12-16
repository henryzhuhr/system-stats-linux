package main

import (
	"context"
	"testing"
	"time"

	"system-stats-linux/internal/notification"
	"system-stats-linux/internal/service"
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
	observe, stop := observeHealth(t.Context(), out)
	defer stop()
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
func TestStopCancelsPendingNotification(t *testing.T) {
	out := make(sink)
	observe, stop := observeHealth(t.Context(), out)
	observe(service.Snapshot{Modules: map[string]service.Status{"cpu": {State: "ok"}}})
	stopped := make(chan struct{})
	go func() {
		stop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("observer did not stop")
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
