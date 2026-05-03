package fivepost

import "log/slog"

type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

type discardLogger struct{}

func (discardLogger) Debug(string, ...any) {}
func (discardLogger) Info(string, ...any)  {}
func (discardLogger) Warn(string, ...any)  {}
func (discardLogger) Error(string, ...any) {}

type SlogLogger struct {
	L *slog.Logger
}

func (s SlogLogger) Debug(msg string, args ...any) {
	if s.L != nil {
		s.L.Debug(msg, args...)
	}
}

func (s SlogLogger) Info(msg string, args ...any) {
	if s.L != nil {
		s.L.Info(msg, args...)
	}
}

func (s SlogLogger) Warn(msg string, args ...any) {
	if s.L != nil {
		s.L.Warn(msg, args...)
	}
}

func (s SlogLogger) Error(msg string, args ...any) {
	if s.L != nil {
		s.L.Error(msg, args...)
	}
}
