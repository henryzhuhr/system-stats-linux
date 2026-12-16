package router

import (
	"github.com/gin-gonic/gin"

	statshandler "system-stats-linux/internal/server/http/handler/stats"
	"system-stats-linux/internal/svc"
	ginmiddleware "system-stats-linux/pkg/middleware/gin"
)

// New 注册只读数据接口和健康检查，并统一装配请求日志与异常恢复中间件。
func New(svcCtx *svc.ServiceContext) (*gin.Engine, error) {
	engine := gin.New()
	engine.RedirectTrailingSlash = false
	// 保持原有只读接口对其它方法返回 405 并携带 Allow 头。
	engine.HandleMethodNotAllowed = true
	engine.Use(
		ginmiddleware.RequestID(),
		ginmiddleware.AccessLog(svcCtx.Logger),
		ginmiddleware.Recovery(svcCtx.Logger),
	)
	if err := engine.SetTrustedProxies(nil); err != nil {
		return nil, err
	}
	registerHealthRoutes(engine, svcCtx)
	registerReadRoute(engine, "/api/v1/stats", statshandler.NewSnapshotHandler(svcCtx))
	registerReadRoute(engine, "/api/v1/history", statshandler.NewHistoryHandler(svcCtx))
	return engine, nil
}

// registerReadRoute 同时注册 GET 与 HEAD，保持原有只读路由对 HEAD 的响应。
func registerReadRoute(engine *gin.Engine, path string, handler gin.HandlerFunc) {
	engine.GET(path, handler)
	engine.HEAD(path, handler)
}
