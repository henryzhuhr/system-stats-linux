package router

import (
	"encoding/json"
	"net/http"
	"system-stats-linux/internal/service"
	"time"
)

type Reader interface {
	History(string, time.Time, time.Time) ([]service.Point, error)
	Latest() (service.Snapshot, bool)
}

func New(reader Reader) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/stats", func(w http.ResponseWriter, r *http.Request) {
		s, ok := reader.Latest()
		if !ok {
			respond(w, 503, map[string]string{"error": "warming up"})
			return
		}
		out := map[string]any{"sampled_at": s.At, "interval_seconds": s.Interval, "modules": s.Modules, "stale": s.Stale}
		for name, v := range s.Data {
			out[name] = v
			out[name+"_status"] = s.Modules[name].State
		}
		respond(w, 200, out)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		s, ok := reader.Latest()
		code := 200
		if !ok || s.Stale {
			code = 503
		}
		out := map[string]any{"stale": s.Stale}
		for name, status := range s.Modules {
			out[name] = status.State
			if status.State != "ok" {
				code = 503
			}
		}
		out["ready"] = code == 200
		respond(w, code, out)
	})
	mux.HandleFunc("GET /api/v1/history", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var from, to time.Time
		for key, target := range map[string]*time.Time{"from": &from, "to": &to} {
			if q.Has(key) {
				v, err := time.Parse(time.RFC3339Nano, q.Get(key))
				if err != nil {
					respond(w, 400, map[string]string{"error": "invalid timestamp"})
					return
				}
				*target = v
			}
		}
		points, err := reader.History(q.Get("module"), from, to)
		if err != nil {
			respond(w, 400, map[string]string{"error": err.Error()})
			return
		}
		respond(w, 200, points)
	})
	return mux
}
func respond(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
