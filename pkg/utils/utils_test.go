package utils

import (
	"log/slog"
	"testing"
)

func TestRandomString(t *testing.T) {
	// Test length
	result := RandomString(10)
	if len(result) != 10 {
		t.Errorf("RandomString(10) returned length %d, want 10", len(result))
	}

	// Test uniqueness (statistically, should be different)
	result2 := RandomString(10)
	if result == result2 {
		t.Error("RandomString() should return different values on consecutive calls")
	}

	// Test empty length
	result3 := RandomString(0)
	if len(result3) != 0 {
		t.Errorf("RandomString(0) returned length %d, want 0", len(result3))
	}
}

func TestCapitalize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "Hello"},
		{"HELLO", "Hello"},
		{"hELLO", "Hello"},
		{"", ""},
		{"a", "A"},
		{"123abc", "123abc"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Capitalize(tt.input)
			if result != tt.expected {
				t.Errorf("Capitalize(%s) = %s, want %s", tt.input, result, tt.expected)
			}
		})
	}
}

func TestStringToInt16(t *testing.T) {
	tests := []struct {
		input    string
		expected int16
		wantErr  bool
	}{
		{"123", 123, false},
		{"-123", -123, false},
		{"0", 0, false},
		{"abc", 0, true},
		{"", 0, true},
		{"32768", 0, true}, // Overflow
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := StringToInt16(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("StringToInt16(%s) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("StringToInt16(%s) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		input    string
		expected slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"DEBUG", slog.LevelDebug},
		{"info", slog.LevelInfo},
		{"INFO", slog.LevelInfo},
		{"warn", slog.LevelWarn},
		{"warning", slog.LevelWarn},
		{"WARN", slog.LevelWarn},
		{"error", slog.LevelError},
		{"fatal", slog.LevelError},
		{"ERROR", slog.LevelError},
		{"unknown", slog.LevelWarn}, // Default
		{"", slog.LevelWarn},        // Default
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := ParseLogLevel(tt.input)
			if result != tt.expected {
				t.Errorf("ParseLogLevel(%s) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}
