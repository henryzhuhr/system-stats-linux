package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"system-stats-linux/internal/service"
	"system-stats-linux/internal/svc"
)

type pendingReader struct {
	started chan struct{}
	release chan struct{}
}

func (p *pendingReader) Latest() (service.Snapshot, bool) {
	close(p.started)
	<-p.release
	return service.Snapshot{
		At:       time.Now().UTC(),
		Interval: 5,
		Data:     map[string]any{},
		Modules:  map[string]service.Status{},
	}, true
}

func (p *pendingReader) History(string, time.Time, time.Time) ([]service.Point, error) {
	return nil, nil
}

func TestShutdownDrainsInFlightRequest(t *testing.T) {
	reader := &pendingReader{started: make(chan struct{}), release: make(chan struct{})}
	api, err := NewHTTP("127.0.0.1:0", &svc.ServiceContext{Logger: slog.New(slog.DiscardHandler), Monitor: reader})
	if err != nil {
		t.Fatal(err)
	}
	listener, err := api.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = api.server.Close() }()
	serving := make(chan error, 1)
	go func() { serving <- api.Serve(listener) }()

	client := &http.Client{Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()
	var wg sync.WaitGroup
	wg.Go(func() {
		res, err := client.Get("http://" + listener.Addr().String() + "/api/v1/stats")
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = res.Body.Close() }()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != http.StatusOK || !strings.Contains(string(body), `"interval_seconds":5`) {
			t.Errorf("snapshot response: %d %s %v", res.StatusCode, body, err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	select {
	case <-reader.started:
	case <-ctx.Done():
		t.Fatal("snapshot read did not start")
	}
	stopped := make(chan error, 1)
	go func() { stopped <- api.Shutdown(ctx) }()
	// Serve 在监听端口关闭时返回。此时在途请求仍应有机会完成。
	select {
	case err := <-serving:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("listener still open")
	}
	close(reader.release)
	wg.Wait()
	if err := <-stopped; err != nil {
		t.Fatal(err)
	}
}
