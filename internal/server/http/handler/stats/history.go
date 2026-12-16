package stats

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"system-stats-linux/internal/svc"
)

// NewHistoryHandler 返回按模块和时间范围查询采样历史的处理器。
func NewHistoryHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := c.Request.URL.Query()
		var from, to time.Time
		for key, target := range map[string]*time.Time{"from": &from, "to": &to} {
			if q.Has(key) {
				v, err := time.Parse(time.RFC3339Nano, q.Get(key))
				if err != nil {
					respond(c, http.StatusBadRequest, gin.H{"error": "invalid timestamp"})
					return
				}
				*target = v
			}
		}
		points, err := svcCtx.Monitor.History(q.Get("module"), from, to)
		if err != nil {
			respond(c, http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		for i := range points {
			points[i].Data = moduleData(points[i].Data)
		}
		respond(c, http.StatusOK, points)
	}
}
