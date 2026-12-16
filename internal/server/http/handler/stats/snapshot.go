package stats

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"system-stats-linux/internal/svc"
)

// NewSnapshotHandler 返回读取最新采样快照的处理器。
func NewSnapshotHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		s, ok := svcCtx.Monitor.Latest()
		if !ok {
			respond(c, http.StatusServiceUnavailable, gin.H{"error": "warming up"})
			return
		}
		out := gin.H{"sampled_at": s.At, "interval_seconds": s.Interval, "modules": s.Modules, "stale": s.Stale}
		for name, v := range s.Data {
			out[name] = moduleData(v)
			out[name+"_status"] = s.Modules[name].State
		}
		respond(c, http.StatusOK, out)
	}
}
