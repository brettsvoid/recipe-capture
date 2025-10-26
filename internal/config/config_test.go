package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		envVars map[string]string
		want    Config
		wantErr bool
	}{
		{
			name:    "defaults when no env vars set",
			envVars: map[string]string{},
			want: Config{
				Server: ServerConfig{
					Host:         "0.0.0.0",
					Port:         8080,
					ReadTimeout:  15 * time.Second,
					WriteTimeout: 30 * time.Second,
					IdleTimeout:  60 * time.Second,
				},
				Log: LoggerConfig{
					Level: "info",
				},
			},
			wantErr: false,
		},
		{
			name: "custom values from env vars",
			envVars: map[string]string{
				"HTTP_HOST":          "localhost",
				"HTTP_PORT":          "3000",
				"HTTP_READ_TIMEOUT":  "10s",
				"HTTP_WRITE_TIMEOUT": "20s",
				"HTTP_IDLE_TIMEOUT":  "30s",
				"LOG_LEVEL":          "debug",
			},
			want: Config{
				Server: ServerConfig{
					Host:         "localhost",
					Port:         3000,
					ReadTimeout:  10 * time.Second,
					WriteTimeout: 20 * time.Second,
					IdleTimeout:  30 * time.Second,
				},
				Log: LoggerConfig{
					Level: "debug",
				},
			},
			wantErr: false,
		},
		{
			name: "invalid port",
			envVars: map[string]string{
				"HTTP_PORT": "invalid",
			},
			wantErr: true,
		},
		{
			name: "invalid read timeout",
			envVars: map[string]string{
				"HTTP_READ_TIMEOUT": "invalid",
			},
			wantErr: true,
		},
		{
			name: "invalid write timeout",
			envVars: map[string]string{
				"HTTP_WRITE_TIMEOUT": "not-a-duration",
			},
			wantErr: true,
		},
		{
			name: "invalid idle timeout",
			envVars: map[string]string{
				"HTTP_IDLE_TIMEOUT": "bad",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear and set environment variables
			clearEnvVars()
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}
			defer clearEnvVars()

			got, err := Load()
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}

			if got.Server.Host != tt.want.Server.Host {
				t.Errorf("Host = %v, want %v", got.Server.Host, tt.want.Server.Host)
			}
			if got.Server.Port != tt.want.Server.Port {
				t.Errorf("Port = %v, want %v", got.Server.Port, tt.want.Server.Port)
			}
			if got.Server.ReadTimeout != tt.want.Server.ReadTimeout {
				t.Errorf("ReadTimeout = %v, want %v", got.Server.ReadTimeout, tt.want.Server.ReadTimeout)
			}
			if got.Server.WriteTimeout != tt.want.Server.WriteTimeout {
				t.Errorf("WriteTimeout = %v, want %v", got.Server.WriteTimeout, tt.want.Server.WriteTimeout)
			}
			if got.Server.IdleTimeout != tt.want.Server.IdleTimeout {
				t.Errorf("IdleTimeout = %v, want %v", got.Server.IdleTimeout, tt.want.Server.IdleTimeout)
			}
			if got.Log.Level != tt.want.Log.Level {
				t.Errorf("Log.Level = %v, want %v", got.Log.Level, tt.want.Log.Level)
			}
		})
	}
}

func TestConfig_Addr(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want string
	}{
		{
			name: "with explicit host",
			cfg: Config{
				Server: ServerConfig{
					Host: "localhost",
					Port: 8080,
				},
			},
			want: "localhost:8080",
		},
		{
			name: "with empty host uses 0.0.0.0",
			cfg: Config{
				Server: ServerConfig{
					Host: "",
					Port: 3000,
				},
			},
			want: "0.0.0.0:3000",
		},
		{
			name: "with custom port",
			cfg: Config{
				Server: ServerConfig{
					Host: "0.0.0.0",
					Port: 9999,
				},
			},
			want: "0.0.0.0:9999",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.Addr(); got != tt.want {
				t.Errorf("Config.Addr() = %v, want %v", got, tt.want)
			}
		})
	}
}

func clearEnvVars() {
	os.Unsetenv("HTTP_HOST")
	os.Unsetenv("HTTP_PORT")
	os.Unsetenv("HTTP_READ_TIMEOUT")
	os.Unsetenv("HTTP_WRITE_TIMEOUT")
	os.Unsetenv("HTTP_IDLE_TIMEOUT")
	os.Unsetenv("LOG_LEVEL")
}
