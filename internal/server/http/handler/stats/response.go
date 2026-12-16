package stats

import "github.com/gin-gonic/gin"

// respond 写出统一的 JSON 响应并禁止缓存。
func respond(c *gin.Context, code int, v any) {
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Type", "application/json")
	c.JSON(code, v)
}
