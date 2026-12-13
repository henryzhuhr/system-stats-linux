package router

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"system-stats-linux/internal/service"
	"testing"
	"time"
)

func TestMonitor(t *testing.T) {
	root := t.TempDir()
	m, err := service.New(root, time.Minute, time.Hour, []string{"memory"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := New(m)
	check := func(path string, code int, part string) {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code || !strings.Contains(w.Body.String(), part) {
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

func TestDashboard(t *testing.T) {
	h := New(nil)
	for path, content := range map[string]string{"/": "text/html", "/dashboard.css": "text/css", "/dashboard.js": "javascript"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), content) || w.Body.Len() == 0 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Errorf("invalid asset %s: %d", path, w.Code)
		}
	}
	for _, path := range []string{"/api/v1/unknown", "/web/index.html", "/api.go"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 {
			t.Errorf("unexpected route %s", path)
		}
	}
}

func TestModuleRoutes(t *testing.T) {
	h := New(nil)
	for _, module := range []string{"", "cpu", "gpu", "memory", "disk", "sensors", "network", "battery", "bluetooth", "clock", "remote"} {
		path := "/stats/"
		if module != "" {
			path += module + "/"
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path+"?minutes=5", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), "/dashboard.js") || strings.Contains(w.Body.String(), "<dialog") {
			t.Errorf("invalid module page %s: %d", path, w.Code)
		}
	}
	for path, want := range map[string]int{"/stats/cpu": 307, "/stats/unknown/": 404, "/stats/cpu/extra": 404, "/stats/dashboard.js": 404} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}
