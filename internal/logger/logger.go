package logger

import (
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

type contextKey string

const TraceIDKey contextKey = "trace_id"

type LogRouter struct {
	appFile      *os.File
	errorFile    *os.File
	redisFile    *os.File
	activemqFile *os.File
	stdout       io.Writer
	stderr       io.Writer
}

// ContextHandler is a custom slog.Handler that extracts trace_id from context
type ContextHandler struct {
	slog.Handler
}

func (h *ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if ctx != nil {
		if traceID, ok := ctx.Value(TraceIDKey).(string); ok {
			r.AddAttrs(slog.String("trace_id", traceID))
		}
	}
	return h.Handler.Handle(ctx, r)
}

func InitLogger() {
	logDir := "logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Fatalf("failed to create log directory: %v", err)
	}

	appFile, err := os.OpenFile(filepath.Join(logDir, "app.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("failed to open app.log: %v", err)
	}

	errorFile, err := os.OpenFile(filepath.Join(logDir, "error.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("failed to open error.log: %v", err)
	}

	redisFile, err := os.OpenFile(filepath.Join(logDir, "redis.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("failed to open redis.log: %v", err)
	}

	activemqFile, err := os.OpenFile(filepath.Join(logDir, "activemq.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("failed to open activemq.log: %v", err)
	}

	router := &LogRouter{
		appFile:      appFile,
		errorFile:    errorFile,
		redisFile:    redisFile,
		activemqFile: activemqFile,
		stdout:       os.Stdout,
		stderr:       os.Stderr,
	}

	// Configure default slog to write JSON to our LogRouter
	jsonHandler := slog.NewJSONHandler(router, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	ctxHandler := &ContextHandler{Handler: jsonHandler}
	slog.SetDefault(slog.New(ctxHandler))

	// Keep standard library log output to our router (for any log.Printf calls)
	log.SetOutput(router)

	// Set Gin writers to route through our logger
	gin.DefaultWriter = router
	gin.DefaultErrorWriter = router
}

func (r *LogRouter) Write(p []byte) (n int, err error) {
	msg := string(p)
	lowerMsg := strings.ToLower(msg)

	// Check if this is an error log
	isError := strings.Contains(lowerMsg, "error") || 
		strings.Contains(lowerMsg, "failed") || 
		strings.Contains(lowerMsg, "fatal") ||
		strings.Contains(lowerMsg, "warn")

	// Check if Gin request log has a status code 4xx or 5xx
	if !isError && strings.Contains(msg, "[GIN]") {
		for status := 400; status <= 599; status++ {
			statusStr := fmt.Sprintf("| %d |", status)
			if strings.Contains(msg, statusStr) {
				isError = true
				break
			}
		}
	}

	// 1. Write to app.log (always)
	_, _ = r.appFile.Write(p)

	// 2. Write to error.log if it is an error
	if isError {
		_, _ = r.errorFile.Write(p)
	}

	// 3. Route to specific logs
	isRedis := strings.Contains(lowerMsg, "redis")
	isMQ := strings.Contains(lowerMsg, "activemq") || strings.Contains(lowerMsg, "stomp")

	if isRedis {
		_, _ = r.redisFile.Write(p)
	}
	if isMQ {
		_, _ = r.activemqFile.Write(p)
	}

	// 4. Console log filter:
	// Only write to terminal if it's a GIN access log OR critical startup logs
	isGinLog := strings.Contains(msg, "[GIN]")
	isStartupLog := strings.Contains(lowerMsg, "connected") || 
		strings.Contains(lowerMsg, "running") || 
		strings.Contains(lowerMsg, "listening") ||
		strings.Contains(lowerMsg, "started")

	if isGinLog || isStartupLog {
		if isError {
			_, _ = r.stderr.Write(p)
		} else {
			_, _ = r.stdout.Write(p)
		}
	}

	return len(p), nil
}
