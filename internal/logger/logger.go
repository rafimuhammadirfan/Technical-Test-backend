package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

type LogRouter struct {
	appFile      *os.File
	errorFile    *os.File
	redisFile    *os.File
	activemqFile *os.File
	stdout       io.Writer
	stderr       io.Writer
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

	// Set standard logger output to our router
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

	// Also check if Gin request log has a status code 4xx or 5xx
	if !isError && strings.Contains(msg, "[GIN]") {
		// A typical Gin log contains something like "| 400 |" or "| 500 |"
		for status := 400; status <= 599; status++ {
			statusStr := fmt.Sprintf("| %d |", status)
			if strings.Contains(msg, statusStr) {
				isError = true
				break
			}
		}
	}

	if isError {
		_, _ = r.stderr.Write(p)
		_, _ = r.errorFile.Write(p)
	} else {
		_, _ = r.stdout.Write(p)
	}

	// Always write to app.log
	_, _ = r.appFile.Write(p)

	// Route to specific logs
	isRedis := strings.Contains(lowerMsg, "redis")
	isMQ := strings.Contains(lowerMsg, "activemq") || strings.Contains(lowerMsg, "stomp")

	if isRedis {
		_, _ = r.redisFile.Write(p)
	}
	if isMQ {
		_, _ = r.activemqFile.Write(p)
	}

	return len(p), nil
}
