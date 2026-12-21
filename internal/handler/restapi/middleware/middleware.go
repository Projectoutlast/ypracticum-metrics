package middleware

import (
	"net/http"
	"time"
)

type logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}

type (
	Middleware struct {
		lg logger
	}

	respData struct {
		status int
		size   int
	}

	loggingResponseWriter struct {
		http.ResponseWriter
		respData *respData
	}
)

func New(lg logger) *Middleware {
	return &Middleware{lg: lg}
}

func (m *Middleware) RequestLogger(h http.Handler) http.Handler {
	logFn := func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		responseData := &respData{status: 0, size: 0}

		lw := loggingResponseWriter{
			ResponseWriter: w,
			respData:       responseData,
		}

		h.ServeHTTP(&lw, r)

		duration := time.Since(start)

		m.lg.Info(
			"request completed",
			"duration", duration.Seconds(),
			"method", r.Method,
			"uri", r.URL.Path,
			"status", responseData.status,
			"size", responseData.size,
		)
	}

	return http.HandlerFunc(logFn)
}

func (r *loggingResponseWriter) Write(b []byte) (int, error) {
	if r.respData.status == 0 {
		r.WriteHeader(http.StatusOK)
	}

	size, err := r.ResponseWriter.Write(b)

	r.respData.size += size

	return size, err
}

func (r *loggingResponseWriter) WriteHeader(statusCode int) {
	r.ResponseWriter.WriteHeader(statusCode)

	r.respData.status = statusCode
}
