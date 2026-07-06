package middleware

import (
	"Skilltest_erajaya/internal/logger"
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

func TraceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		bytes := make([]byte, 8)
		_, _ = rand.Read(bytes)
		traceID := hex.EncodeToString(bytes)

		c.Set(string(logger.TraceIDKey), traceID)

		ctx := context.WithValue(c.Request.Context(), logger.TraceIDKey, traceID)
		c.Request = c.Request.WithContext(ctx)

		c.Writer.Header().Set("X-Trace-ID", traceID)

		c.Next()
	}
}
