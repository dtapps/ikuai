package gin_middleware

import (
	"log/slog"
	"strings"

	"github.com/gin-gonic/gin"
)

// ContentTypeMiddleware 根据请求路径设置响应 Content-Type
func ContentTypeMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		var contentType string
		switch {
		case path == "/captcha" || path == "/captcha/verify" ||
			strings.HasPrefix(path, "/account") ||
			strings.HasPrefix(path, "/task-info"):
			contentType = "application/json; charset=utf-8"
		default:
			contentType = "text/html; charset=utf-8"
		}
		c.Header("Content-Type", contentType)
		if logger != nil {
			logger.DebugContext(c.Request.Context(), "[CORS] set content type",
				slog.String("path", path),
				slog.String("contentType", contentType),
			)
		}
		c.Next()
	}
}
