package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger(c *gin.Context) {
	start := time.Now()
	c.Next()

	level := slog.LevelInfo
	details := []slog.Attr{
		slog.String("method", c.Request.Method),
		slog.String("path", c.Request.URL.Path),
		slog.Int("status", c.Writer.Status()),
		slog.Duration("took", time.Since(start)),
		slog.String("id", c.Writer.Header().Get(requestIDHeader)),
	}
	if failure := c.Errors.Last(); failure != nil {
		level = slog.LevelError
		details = append(details, slog.String("error", failure.Error()))
	}
	slog.LogAttrs(c.Request.Context(), level, "request", details...)
}
