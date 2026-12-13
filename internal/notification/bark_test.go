package notification

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBark(t *testing.T) {
	for _, tc := range []struct {
		status  int
		body    string
		success bool
	}{
		{200, `{"code":200}`, true}, {200, `{"code":400,"message":"synthetic"}`, false}, {200, "invalid", false}, {500, `{"code":200}`, false}, {307, "", false},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var v map[string]string
			if r.Method != "POST" || r.RequestURI != "/api/push" || r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&v) != nil || v["device_key"] != "synthetic" || v["body"] != "内容" || v["title"] != "测试" {
				t.Error("unexpected request")
			}
			if tc.status == 307 {
				w.Header().Set("Location", "/redirect")
			}
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		}))
		b, err := NewBark(s.URL+"/api/", "synthetic")
		if err != nil {
			t.Fatal(err)
		}
		err = b.Notify(t.Context(), Event{"测试", "内容"})
		s.Close()
		if (err == nil) != tc.success || err != nil && strings.Contains(err.Error(), "synthetic") {
			t.Fatal("unexpected result")
		}
	}
}
func TestBarkConfig(t *testing.T) {
	for _, s := range []string{"http://example.com", "https://example.com/?token=x", "https://user@example.com"} {
		if _, e := NewBark(s, "synthetic"); e == nil {
			t.Error("unsafe endpoint")
		}
	}
	b, e := NewBark("", "synthetic")
	if e != nil || b.endpoint != "https://api.day.app/push" {
		t.Fatal("default endpoint")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if !errors.Is(b.Notify(ctx, Event{}), context.Canceled) {
		t.Error("cancellation")
	}
}
