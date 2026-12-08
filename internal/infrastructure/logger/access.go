package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type AccessEvent struct {
	Timestamp   time.Time `json:"@timestamp"`
	Level       string    `json:"log.level"`
	Message     string    `json:"message"`
	ServiceName string    `json:"service.name"`
	Version     string    `json:"service.version"`
	Environment string    `json:"service.environment"`
	Dataset     string    `json:"event.dataset"`
	Action      string    `json:"event.action"`
	Outcome     string    `json:"event.outcome"`
	Duration    int64     `json:"event.duration"`
	RequestID   string    `json:"http.request.id"`
	Method      string    `json:"http.request.method"`
	StatusCode  int       `json:"http.response.status_code"`
	Path        string    `json:"url.path"`
	ClientIP    string    `json:"client.ip"`
	UserID      string    `json:"user.id"`
	Module      string    `json:"labels.module"`
}

type AccessFiles struct {
	successPath string
	errorPath   string
	mu          sync.Mutex
}

func NewAccessFiles(successPath, errorPath string) *AccessFiles {
	return &AccessFiles{successPath: successPath, errorPath: errorPath}
}

func (w *AccessFiles) Write(event AccessEvent) error {
	template := w.successPath
	if event.Outcome == "failure" {
		template = w.errorPath
	}
	path := strings.NewReplacer(
		"{Year-Month}", event.Timestamp.Format("2006-01"),
		"{Day}", event.Timestamp.Format("02"),
	).Replace(template)

	w.mu.Lock()
	defer w.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return fmt.Errorf("create access log directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0640)
	if err != nil {
		return fmt.Errorf("open access log: %w", err)
	}
	writeErr := json.NewEncoder(file).Encode(event)
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("write access log: %w", writeErr)
	}
	return closeErr
}
