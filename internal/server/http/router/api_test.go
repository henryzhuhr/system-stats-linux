package router_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"system-stats-linux/internal/server/http/router"
	"system-stats-linux/internal/service"
	"system-stats-linux/internal/svc"
)

func newEngine(t *testing.T, reader service.Reader) http.Handler {
	t.Helper()
	engine, err := router.New(&svc.ServiceContext{Logger: slog.New(slog.DiscardHandler), Monitor: reader})
	if err != nil {
		t.Fatal(err)
	}
	return engine
}

type fixedReader struct{}

func (fixedReader) Latest() (service.Snapshot, bool) {
	return service.Snapshot{
		At:       time.Now().UTC(),
		Interval: 1,
		Data:     map[string]any{},
		Modules:  map[string]service.Status{"host": {State: "ok"}},
	}, true
}

func (fixedReader) History(string, time.Time, time.Time) ([]service.Point, error) {
	return []service.Point{}, nil
}

func TestMonitor(t *testing.T) {
	root := t.TempDir()
	m, err := service.New(root, time.Minute, time.Hour, []string{"memory"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := newEngine(t, m)
	check := func(path string, code int, part string) {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code || !strings.Contains(w.Body.String(), part) || w.Header().Get("X-Request-ID") == "" ||
			w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	check("/healthz", 503, "false")
	check("/api/v1/stats", 503, "warming")
	if err := os.Mkdir(filepath.Join(root, "proc"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(data string) {
		if err := os.WriteFile(filepath.Join(root, "proc", "meminfo"), []byte(data+"Cached: 1 kB\nSwapTotal: 0 kB\nSwapFree: 0 kB\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("MemTotal: 4 kB\nMemAvailable: 1 kB\n")
	m.Sample()
	check("/healthz", 200, "true")
	write("MemTotal: 1 kB\nMemAvailable: 2 kB\n")
	check("/api/v1/stats", 200, `"used_bytes":3072,"usage_percent":75`)
	m.Sample()
	check("/api/v1/history?module=memory", 200, "3072")
	check("/api/v1/history?module=bad", 400, "error")
	check("/api/v1/history?module=memory&to=bad", 400, "error")
	check("/healthz", 503, "error")
	check("/api/v1/stats", 200, `"memory":null`)
}

func TestNoPageRoutes(t *testing.T) {
	h := newEngine(t, nil)
	for _, path := range []string{"/", "/stats/", "/stats/cpu", "/stats/cpu/", "/dashboard.css", "/dashboard.js"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}

func TestReadMethods(t *testing.T) {
	h := newEngine(t, fixedReader{})
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, "/api/v1/stats", nil))
		if w.Code != http.StatusOK {
			t.Errorf("%s /api/v1/stats: %d", method, w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/stats", nil))
	if w.Code != http.StatusMethodNotAllowed || !strings.Contains(w.Header().Get("Allow"), "GET") || !strings.Contains(w.Header().Get("Allow"), "HEAD") {
		t.Errorf("wrong method: %d allow=%q", w.Code, w.Header().Get("Allow"))
	}
}

func TestRequestIDPassthrough(t *testing.T) {
	h := newEngine(t, fixedReader{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/stats", nil)
	req.Header.Set("X-Request-ID", "demo-id")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Header().Get("X-Request-ID") != "demo-id" {
		t.Fatalf("request ID not preserved: %d %q", w.Code, w.Header().Get("X-Request-ID"))
	}
}

type healthReader struct {
	fixedReader
	snapshot service.Snapshot
}

func (r healthReader) Latest() (service.Snapshot, bool) { return r.snapshot, true }

func TestHealthScope(t *testing.T) {
	for _, tc := range []struct {
		name, state string
		stale       bool
		code        int
	}{
		{"sensors", "denied", false, http.StatusOK},
		{"battery", "timeout", false, http.StatusOK},
		{"gpu", "unsupported", false, http.StatusOK},
		{"bluetooth", "error", false, http.StatusOK},
		{"memory", "timeout", false, http.StatusServiceUnavailable},
		{"cpu", "ok", true, http.StatusServiceUnavailable},
	} {
		s, _ := fixedReader{}.Latest()
		s.Stale = tc.stale
		s.Modules[tc.name] = service.Status{State: tc.state}
		w := httptest.NewRecorder()
		newEngine(t, healthReader{snapshot: s}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), `"`+tc.name+`":"`+tc.state+`"`) {
			t.Errorf("%s: %d %s", tc.name, w.Code, w.Body)
		}
	}
}
