package types

type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

type DefaultLogger struct{}

func (l *DefaultLogger) Debug(msg string, args ...any) {}
func (l *DefaultLogger) Info(msg string, args ...any)  {}
func (l *DefaultLogger) Warn(msg string, args ...any)  {}
func (l *DefaultLogger) Error(msg string, args ...any) {}

type WSAuthFailureError struct {
	MaxAttempts int
}

func (e *WSAuthFailureError) Error() string {
	return "max auth failure attempts exceeded"
}

type WSReconnectExhaustedError struct {
	MaxAttempts int
}

func (e *WSReconnectExhaustedError) Error() string {
	return "max reconnect attempts exceeded"
}

