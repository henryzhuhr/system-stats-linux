package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"system-stats-linux/internal/server/http/router"
	"system-stats-linux/internal/svc"
)

type HTTP struct {
	server *http.Server
}

const (
	// httpReadHeaderTimeout 是读取请求头的最大时长。
	httpReadHeaderTimeout = 5 * time.Second
	// httpReadTimeout 是读取整个请求的最大时长。
	httpReadTimeout = 10 * time.Second
	// httpWriteTimeout 是处理并写出响应的最大时长，从读完请求头开始计时。
	httpWriteTimeout = httpReadTimeout + 5*time.Second
	// httpIdleTimeout 是保持空闲连接的最大时长。
	httpIdleTimeout = 60 * time.Second
)

// NewHTTP 组装只读查询路由；监听地址需在调用方校验为回环地址。
func NewHTTP(addr string, svcCtx *svc.ServiceContext) (*HTTP, error) {
	engine, err := router.New(svcCtx)
	if err != nil {
		return nil, fmt.Errorf("create router: %w", err)
	}
	return &HTTP{server: &http.Server{
		Addr:              addr,
		Handler:           engine,
		ReadHeaderTimeout: httpReadHeaderTimeout,
		ReadTimeout:       httpReadTimeout,
		WriteTimeout:      httpWriteTimeout,
		IdleTimeout:       httpIdleTimeout,
	}}, nil
}

// Listen 绑定监听端口，供调用方在输出启动日志前确认服务已就绪。
func (s *HTTP) Listen() (net.Listener, error) {
	listener, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return nil, fmt.Errorf("listen HTTP: %w", err)
	}
	return listener, nil
}

// Serve 在已绑定的监听器上处理请求，正常关闭不视为错误。
func (s *HTTP) Serve(listener net.Listener) error {
	if err := s.server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}

// Shutdown 停止接收新请求，并在调用方期限内等待在途请求完成。
func (s *HTTP) Shutdown(ctx context.Context) error {
	if err := s.server.Shutdown(ctx); err != nil {
		_ = s.server.Close()
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}
	return nil
}
