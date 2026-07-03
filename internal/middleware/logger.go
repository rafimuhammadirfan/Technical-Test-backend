package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// StructuredLogger logs HTTP requests using slog in structured JSON
func StructuredLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)

		// Create trace context
		ctx := c.Request.Context()

		status := c.Writer.Status()

		// Determine log level and attributes
		attrs := []any{
			slog.String("method", c.Request.Method),
			slog.String("path", path),
			slog.String("query", query),
			slog.String("ip", c.ClientIP()),
			slog.Int("status", status),
			slog.Float64("latency_ms", float64(latency.Nanoseconds())/1e6),
		}

		if len(c.Errors) > 0 {
			for _, e := range c.Errors.Errors() {
				slog.ErrorContext(ctx, "request completed with errors", append(attrs, slog.String("error", e))...)
			}
		} else {
			// Clean prefix for GIN logger so LogRouter knows it's a HTTP access log
			slog.InfoContext(ctx, "[GIN] HTTP Request", attrs...)
		}
	}
}
