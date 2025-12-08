package logger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

type LogEntry struct {
	Timestamp time.Time
	Level     LogLevel
	Message   string
	Context   map[string]interface{}
}

type Logger struct {
	mu         sync.RWMutex
	entries    []LogEntry
	maxEntries int
	file       *os.File
	minLevel   LogLevel
}

var globalLogger *Logger
var once sync.Once

func InitLogger(logDir string, maxEntries int) error {
	var err error
	once.Do(func() {
		if err = os.MkdirAll(logDir, 0755); err != nil {
			return
		}

		logFile := filepath.Join(logDir, fmt.Sprintf("context-plus-%s.log", time.Now().Format("2006-01-02")))
		file, fileErr := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if fileErr != nil {
			err = fileErr
			return
		}

		globalLogger = &Logger{
			entries:    make([]LogEntry, 0, maxEntries),
			maxEntries: maxEntries,
			file:       file,
			minLevel:   INFO,
		}
	})
	return err
}

func GetLogger() *Logger {
	if globalLogger == nil {
		log.Println("Logger not initialized, using default")
		_ = InitLogger(os.TempDir(), 1000)
	}
	return globalLogger
}

func (l *Logger) log(level LogLevel, message string, context map[string]interface{}) {
	if level < l.minLevel {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
		Context:   context,
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// Add to memory buffer
	l.entries = append(l.entries, entry)
	if len(l.entries) > l.maxEntries {
		l.entries = l.entries[1:]
	}

	// Write to file
	if l.file != nil {
		levelStr := []string{"DEBUG", "INFO", "WARN", "ERROR"}[level]
		logLine := fmt.Sprintf("[%s] %s: %s\n", entry.Timestamp.Format(time.RFC3339), levelStr, message)
		if context != nil {
			logLine += fmt.Sprintf("  Context: %v\n", context)
		}
		l.file.WriteString(logLine)
	}
}

func (l *Logger) Debug(message string, context ...map[string]interface{}) {
	ctx := make(map[string]interface{})
	if len(context) > 0 {
		ctx = context[0]
	}
	l.log(DEBUG, message, ctx)
}

func (l *Logger) Info(message string, context ...map[string]interface{}) {
	ctx := make(map[string]interface{})
	if len(context) > 0 {
		ctx = context[0]
	}
	l.log(INFO, message, ctx)
}

func (l *Logger) Warn(message string, context ...map[string]interface{}) {
	ctx := make(map[string]interface{})
	if len(context) > 0 {
		ctx = context[0]
	}
	l.log(WARN, message, ctx)
}

func (l *Logger) Error(message string, context ...map[string]interface{}) {
	ctx := make(map[string]interface{})
	if len(context) > 0 {
		ctx = context[0]
	}
	l.log(ERROR, message, ctx)
}

func (l *Logger) GetRecentLogs(limit int) []LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if limit <= 0 || limit > len(l.entries) {
		limit = len(l.entries)
	}

	start := len(l.entries) - limit
	result := make([]LogEntry, limit)
	copy(result, l.entries[start:])
	return result
}

func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// Global convenience functions
func Debug(message string, context ...map[string]interface{}) {
	GetLogger().Debug(message, context...)
}

func Info(message string, context ...map[string]interface{}) {
	GetLogger().Info(message, context...)
}

func Warn(message string, context ...map[string]interface{}) {
	GetLogger().Warn(message, context...)
}

func Error(message string, context ...map[string]interface{}) {
	GetLogger().Error(message, context...)
}
