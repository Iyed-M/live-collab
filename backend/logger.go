package main

import (
	"io"
	"log/slog"
)

type LoggerFormat uint8

const (
	LoggerFormatJSON LoggerFormat = iota
	LoggerFormatText
)

func newLogger(level slog.Level, format LoggerFormat, w io.Writer) *slog.Logger {
	var handler slog.Handler
	opts := &slog.HandlerOptions{Level: level}
	if format == LoggerFormatJSON {
		handler = slog.NewJSONHandler(w, opts)
	} else {
		handler = slog.NewTextHandler(w, opts)
	}
	logger := slog.New(handler)
	return logger
}
