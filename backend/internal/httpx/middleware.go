// Package httpx contains framework-agnostic HTTP middleware and helpers
// shared by all command binaries that expose HTTP surfaces.
package httpx

import (
	"context"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/incidentiq/backend/internal/auth"
)

// RequestID generates a v4 UUID per request and exposes it via:
//   - response header X-Request-ID (so clients can include it in bug reports)
//   - request context (so the logger middleware picks it up)
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)
		ctx := auth.WithTraceID(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Logger injects a request-scoped zerolog.Logger into context. The base
// logger is captured at server startup; per-request fields (request_id, route,
// method) are added here. Handlers retrieve it via zerolog.Ctx(ctx).
func Logger(base zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rid := auth.TraceIDFrom(r.Context())

			l := base.With().
				Str("request_id", rid).
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Logger()
			ctx := l.WithContext(r.Context())

			rec := &statusRecorder{ResponseWriter: w, status: 200}
			next.ServeHTTP(rec, r.WithContext(ctx))

			l.Info().
				Int("status", rec.status).
				Dur("duration_ms", time.Since(start)).
				Int64("bytes", rec.bytes).
				Msg("http")
		})
	}
}

// Recover catches panics from downstream handlers, logs them with stack, and
// returns 500 to the client. Without this a panic would kill the whole server.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				zerolog.Ctx(r.Context()).
					Error().
					Interface("panic", rec).
					Bytes("stack", debug.Stack()).
					Msg("handler panic recovered")
				WriteError(w, http.StatusInternalServerError, "internal", "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Timeout wraps the request context with a deadline, satisfying non-negotiable
// #6 (every HTTP handler has a 30s timeout context). SSE handlers should opt
// out by routing through a separate stack.
func Timeout(d time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.bytes += int64(n)
	return n, err
}

// Flush exposes the underlying flusher so SSE keeps working through the stack.
func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
