package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"playlist-manager/pkg/utils"
)

const logFilePath = "log.json"

func formatMessage(message any) string {
	switch value := message.(type) {
	case string:
		return value
	case error:
		return value.Error()
	default:
		return fmt.Sprintf("%v", value)
	}
}

func createJSONHandler(writer io.Writer, level slog.Level) slog.Handler {
	return slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			if attr.Key == slog.TimeKey {
				return slog.Attr{
					Key:   slog.TimeKey,
					Value: slog.TimeValue(time.Now().UTC()),
				}
			}
			return attr
		},
	})
}

func Init(level string) {
	logLevel := utils.ParseLogLevel(level)

	logFile, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		Fatal(fmt.Sprintf("failed to open log file: %v", err))
	}

	handler := createJSONHandler(logFile, logLevel)
	slog.SetDefault(slog.New(handler))
}

func Debug(message any, args ...any) {
	slog.Debug(formatMessage(message), args...)
}

func DebugSource(message any, source string) {
	slog.Debug(formatMessage(message), "source", source)
}

func Info(message any, args ...any) {
	slog.Info(formatMessage(message), args...)
}

func InfoSource(message any, source string) {
	slog.Info(formatMessage(message), "source", source)
}

func Warn(message any, args ...any) {
	slog.Warn(formatMessage(message), args...)
}

func WarnSource(message any, source string) {
	slog.Warn(formatMessage(message), "source", source)
}

func Error(message any, args ...any) {
	slog.Error(formatMessage(message), args...)
}

func ErrorSource(message any, source string) {
	slog.Error(formatMessage(message), "source", source)
}

func Fatal(message any, args ...any) {
	slog.Error(formatMessage(message), args...)
	os.Exit(1)
}

func FatalSource(message any, source string) {
	slog.Error(formatMessage(message), "source", source)
	os.Exit(1)
}

func Panic(message any, args ...any) {
	formatted := formatMessage(message)
	slog.Error(formatted, args...)
	panic(formatted)
}

func PanicSource(message any, source string) {
	formatted := formatMessage(message)
	slog.Error(formatted, "source", source)
	panic(formatted)
}
