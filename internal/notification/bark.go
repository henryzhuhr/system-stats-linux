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

// Notifier 发送一条通知，具体渠道决定请求格式和错误处理。
type Notifier interface {
	// Notify 发送一条通知并返回渠道结果；调用方负责传入期限和决定是否重试。
	Notify(context.Context, Event) error
}

const (
	// barkTimeout 是单次 Bark 推送请求的超时时间。
	barkTimeout = 10 * time.Second
	// maxBarkResponseBytes 是允许读取的 Bark 响应体上限，超出视为无效响应。
	maxBarkResponseBytes = 8192
)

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
		Timeout:       barkTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

// Notify implements [Notifier.Notify].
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
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBarkResponseBytes+1))
	if err != nil || len(raw) > maxBarkResponseBytes || json.Unmarshal(raw, &result) != nil || result.Code != 200 {
		return errors.New("Bark did not confirm delivery request")
	}
	return nil
}
