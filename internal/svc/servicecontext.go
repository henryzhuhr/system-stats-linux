package svc

import (
	"log/slog"

	"system-stats-linux/internal/service"
)

// ServiceContext 只存放进程级依赖。请求上下文由协议入口传给用例。
type ServiceContext struct {
	Logger  *slog.Logger
	Monitor service.Reader
}
