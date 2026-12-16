package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"system-stats-linux/internal/svc"
)

// registerHealthRoutes 注册健康检查接口，任一已启用核心模块异常时返回 503。
func registerHealthRoutes(engine *gin.Engine, svcCtx *svc.ServiceContext) {
	registerReadRoute(engine, "/healthz", func(c *gin.Context) {
		s, ok := svcCtx.Monitor.Latest()
		code := http.StatusOK
		if !ok || s.Stale {
			code = http.StatusServiceUnavailable
		}
		out := gin.H{"stale": s.Stale}
		for name, status := range s.Modules {
			out[name] = status.State
			switch name {
			case "gpu", "sensors", "battery", "bluetooth":
				continue
			}
			if status.State != "ok" {
				code = http.StatusServiceUnavailable
			}
		}
		out["ready"] = code == http.StatusOK
		c.Header("Cache-Control", "no-store")
		c.Header("Content-Type", "application/json")
		c.JSON(code, out)
	})
}
