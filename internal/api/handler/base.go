package handler

import (
	"crypto/rand"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"saas-go/internal/infrastructure/logger"

	"github.com/gin-gonic/gin"
)

var requestIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,128}$`)

// AccessLog records the final response for handlers registered on the router.
func AccessLog(files *logger.AccessFiles, log *slog.Logger, version, environment string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		requestID := c.GetHeader("X-Request-ID")
		if !requestIDPattern.MatchString(requestID) {
			requestID = "req-" + rand.Text()
		}
		c.Header("X-Request-ID", requestID)
		c.Next()

		completed := time.Now()
		status := c.Writer.Status()
		level, outcome := "info", "success"
		if status >= http.StatusBadRequest {
			level, outcome = "error", "failure"
		}

		path := c.Request.URL.Path
		module := "http"
		if route := c.FullPath(); route == "/health" {
			module = "health"
		} else if route, ok := strings.CutPrefix(route, "/api/v1/"); ok {
			module, _, _ = strings.Cut(route, "/")
		}
		clientIP, _, _ := net.SplitHostPort(c.Request.RemoteAddr)

		event := logger.AccessEvent{
			Timestamp: completed.UTC(), Level: level, Message: "HTTP request completed",
			ServiceName: "saas-go", Version: version, Environment: environment,
			Dataset: "saas-go.access", Action: "http_request", Outcome: outcome,
			Duration:  completed.Sub(start).Nanoseconds(),
			RequestID: requestID, Method: c.Request.Method, StatusCode: status,
			Path: path, ClientIP: clientIP, UserID: c.GetString("user.id"), Module: module,
		}
		if err := files.Write(event); err != nil {
			log.Error("write HTTP access log", "http.request.id", requestID, "error", err)
		}
	}
}
