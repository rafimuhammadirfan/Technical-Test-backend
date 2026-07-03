package middleware

import (
	"Skilltest_erajaya/internal/logger"
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

// TraceMiddleware generates a unique trace ID for each request and injects it into contexts
func TraceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Generate trace ID (8 bytes = 16-character hex string)
		bytes := make([]byte, 8)
		_, _ = rand.Read(bytes)
		traceID := hex.EncodeToString(bytes)

		// Set in Gin context
		c.Set(string(logger.TraceIDKey), traceID)

		// Inject into standard Go context
		ctx := context.WithValue(c.Request.Context(), logger.TraceIDKey, traceID)
		c.Request = c.Request.WithContext(ctx)

		// Set response header
		c.Writer.Header().Set("X-Trace-ID", traceID)

		c.Next()
	}
}
