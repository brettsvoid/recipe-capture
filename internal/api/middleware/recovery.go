package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

// Recovery returns middleware that recovers from panics in HTTP handlers.
// It logs the panic and stack trace, then returns a 500 Internal Server Error.
func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if next == nil {
			next = http.DefaultServeMux
		}
		if logger == nil {
			logger = slog.Default()
		}

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					// Get logger from context if available
					reqLogger := LoggerFromContext(r.Context())
					if reqLogger == nil {
						reqLogger = logger
					}

					// Log the panic with stack trace
					reqLogger.Error("panic recovered",
						"error", err,
						"stack", string(debug.Stack()),
						"method", r.Method,
						"path", r.URL.Path,
					)

					// Return 500 error to client
					http.Error(w,
						http.StatusText(http.StatusInternalServerError),
						http.StatusInternalServerError,
					)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// MustRecover wraps a handler function and converts panics to errors.
// This is useful for wrapping individual handlers that may panic.
func MustRecover(fn func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				logger := LoggerFromContext(r.Context())
				if logger != nil {
					logger.Error("handler panic",
						"error", err,
						"stack", string(debug.Stack()),
					)
				}
				http.Error(w,
					http.StatusText(http.StatusInternalServerError),
					http.StatusInternalServerError,
				)
			}
		}()

		if err := fn(w, r); err != nil {
			logger := LoggerFromContext(r.Context())
			if logger != nil {
				logger.Error("handler error", "error", err)
			}
			http.Error(w,
				http.StatusText(http.StatusInternalServerError),
				http.StatusInternalServerError,
			)
		}
	}
}
