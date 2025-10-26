package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"

	"recipe-capture/internal/config"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name      string
		cfg       config.LoggerConfig
		wantLevel slog.Level
	}{
		{
			name:      "debug level",
			cfg:       config.LoggerConfig{Level: "debug"},
			wantLevel: slog.LevelDebug,
		},
		{
			name:      "info level",
			cfg:       config.LoggerConfig{Level: "info"},
			wantLevel: slog.LevelInfo,
		},
		{
			name:      "warn level",
			cfg:       config.LoggerConfig{Level: "warn"},
			wantLevel: slog.LevelWarn,
		},
		{
			name:      "warning level (alias)",
			cfg:       config.LoggerConfig{Level: "warning"},
			wantLevel: slog.LevelWarn,
		},
		{
			name:      "error level",
			cfg:       config.LoggerConfig{Level: "error"},
			wantLevel: slog.LevelError,
		},
		{
			name:      "invalid level defaults to info",
			cfg:       config.LoggerConfig{Level: "invalid"},
			wantLevel: slog.LevelInfo,
		},
		{
			name:      "empty level defaults to info",
			cfg:       config.LoggerConfig{Level: ""},
			wantLevel: slog.LevelInfo,
		},
		{
			name:      "case insensitive DEBUG",
			cfg:       config.LoggerConfig{Level: "DEBUG"},
			wantLevel: slog.LevelDebug,
		},
		{
			name:      "case insensitive ERROR",
			cfg:       config.LoggerConfig{Level: "ERROR"},
			wantLevel: slog.LevelError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use a buffer to capture log output
			var buf bytes.Buffer
			handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{
				Level: parseLevel(tt.cfg.Level),
			})
			logger := slog.New(handler)

			// Test that the logger is configured with the correct level
			// by attempting to log at different levels
			logger.Debug("debug message")
			logger.Info("info message")
			logger.Warn("warn message")
			logger.Error("error message")

			// Parse the log output to verify correct level filtering
			output := buf.String()
			lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))

			// Count how many messages were logged
			var debugCount, infoCount, warnCount, errorCount int
			for _, line := range lines {
				if len(line) == 0 {
					continue
				}
				var entry map[string]interface{}
				if err := json.Unmarshal(line, &entry); err != nil {
					t.Fatalf("failed to parse log line: %v", err)
				}
				switch entry["level"] {
				case "DEBUG":
					debugCount++
				case "INFO":
					infoCount++
				case "WARN":
					warnCount++
				case "ERROR":
					errorCount++
				}
			}

			// Verify level filtering worked correctly
			switch tt.wantLevel {
			case slog.LevelDebug:
				if debugCount == 0 || infoCount == 0 || warnCount == 0 || errorCount == 0 {
					t.Errorf("Debug level should log all messages, got debug=%d info=%d warn=%d error=%d",
						debugCount, infoCount, warnCount, errorCount)
				}
			case slog.LevelInfo:
				if debugCount > 0 {
					t.Errorf("Info level should not log debug messages, got %s", output)
				}
				if infoCount == 0 || warnCount == 0 || errorCount == 0 {
					t.Errorf("Info level should log info/warn/error, got info=%d warn=%d error=%d",
						infoCount, warnCount, errorCount)
				}
			case slog.LevelWarn:
				if debugCount > 0 || infoCount > 0 {
					t.Errorf("Warn level should not log debug/info messages, got %s", output)
				}
				if warnCount == 0 || errorCount == 0 {
					t.Errorf("Warn level should log warn/error, got warn=%d error=%d",
						warnCount, errorCount)
				}
			case slog.LevelError:
				if debugCount > 0 || infoCount > 0 || warnCount > 0 {
					t.Errorf("Error level should only log error messages, got %s", output)
				}
				if errorCount == 0 {
					t.Errorf("Error level should log error messages, got none")
				}
			}
		})
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		name  string
		level string
		want  slog.Level
	}{
		{name: "debug", level: "debug", want: slog.LevelDebug},
		{name: "DEBUG", level: "DEBUG", want: slog.LevelDebug},
		{name: "info", level: "info", want: slog.LevelInfo},
		{name: "INFO", level: "INFO", want: slog.LevelInfo},
		{name: "warn", level: "warn", want: slog.LevelWarn},
		{name: "WARN", level: "WARN", want: slog.LevelWarn},
		{name: "warning", level: "warning", want: slog.LevelWarn},
		{name: "WARNING", level: "WARNING", want: slog.LevelWarn},
		{name: "error", level: "error", want: slog.LevelError},
		{name: "ERROR", level: "ERROR", want: slog.LevelError},
		{name: "invalid defaults to info", level: "invalid", want: slog.LevelInfo},
		{name: "empty defaults to info", level: "", want: slog.LevelInfo},
		{name: "whitespace defaults to info", level: "  ", want: slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseLevel(tt.level)
			if got != tt.want {
				t.Errorf("parseLevel(%q) = %v, want %v", tt.level, got, tt.want)
			}
		})
	}
}
