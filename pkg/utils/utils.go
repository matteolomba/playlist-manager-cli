package utils

import (
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// RandomString generates a cryptographically secure random alphanumeric string of the specified length.
func RandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	result := make([]byte, length)
	for i := range result {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			panic("crypto/rand failed: " + err.Error())
		}
		result[i] = charset[n.Int64()]
	}
	return string(result)
}

// Capitalize converts the first character to uppercase and the rest to lowercase.
func Capitalize(input string) string {
	if input == "" {
		return input
	}
	input = strings.ToLower(input)
	return strings.ToUpper(input[:1]) + input[1:]
}

// StringToInt16 parses a string into an int16 value.
func StringToInt16(input string) (int16, error) {
	value, err := strconv.ParseInt(input, 10, 16)
	if err != nil {
		return 0, fmt.Errorf("parsing int16: %w", err)
	}
	return int16(value), nil
}

// ParseLogLevel converts a log level string to slog.Level.
func ParseLogLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error", "fatal":
		return slog.LevelError
	default:
		return slog.LevelWarn
	}
}

// ClearTerminal clears the terminal screen based on the operating system.
func ClearTerminal() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux", "darwin":
		cmd = exec.Command("clear")
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("clearing terminal: %w", err)
	}

	return nil
}
