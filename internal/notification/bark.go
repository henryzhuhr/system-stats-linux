package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Event struct{ Title, Body string }

type Notifier interface {
	Notify(context.Context, Event) error
}

type Bark struct {
	endpoint, key string
	client        *http.Client
}

func NewBark(server, key string) (*Bark, error) {
	if server == "" {
		server = "https://api.day.app"
	}
	u, err := url.Parse(server)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return nil, errors.New("invalid Bark server URL")
	}
	localHTTP := u.Scheme == "http" && net.ParseIP(u.Hostname()).IsLoopback()
	if u.Scheme != "https" && !localHTTP {
		return nil, errors.New("Bark requires HTTPS outside IP loopback")
	}
	if strings.TrimSpace(key) == "" {
		return nil, errors.New("missing Bark device key")
	}
	return &Bark{endpoint: u.JoinPath("push").String(), key: strings.TrimSpace(key), client: &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (b *Bark) Notify(ctx context.Context, event Event) error {
	payload, err := json.Marshal(map[string]string{"title": event.Title, "body": event.Body, "device_key": b.key, "group": "system-stats-linux"})
	if err != nil {
		return errors.New("invalid Bark payload")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.endpoint, bytes.NewReader(payload))
	if err != nil {
		return errors.New("invalid Bark request")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("Bark request failed")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return errors.New("Bark HTTP request rejected")
	}
	var result struct {
		Code int `json:"code"`
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8193))
	if err != nil || len(raw) > 8192 || json.Unmarshal(raw, &result) != nil || result.Code != 200 {
		return errors.New("Bark did not confirm delivery request")
	}
	return nil
}
