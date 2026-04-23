package logger

import (
	"fmt"
	"time"
)

type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

type DefaultLogger struct {
	prefix string
}

func New(prefix string) *DefaultLogger {
	return &DefaultLogger{prefix: prefix}
}

func (l *DefaultLogger) formatTime() string {
	return time.Now().Format(time.RFC3339)
}

func (l *DefaultLogger) Debug(msg string, args ...any) {
	fmt.Printf("[%s] [%s] [DEBUG] %s %v\n", l.formatTime(), l.prefix, msg, args)
}

func (l *DefaultLogger) Info(msg string, args ...any) {
	fmt.Printf("[%s] [%s] [INFO] %s %v\n", l.formatTime(), l.prefix, msg, args)
}

func (l *DefaultLogger) Warn(msg string, args ...any) {
	fmt.Printf("[%s] [%s] [WARN] %s %v\n", l.formatTime(), l.prefix, msg, args)
}

func (l *DefaultLogger) Error(msg string, args ...any) {
	fmt.Printf("[%s] [%s] [ERROR] %s %v\n", l.formatTime(), l.prefix, msg, args)
}
