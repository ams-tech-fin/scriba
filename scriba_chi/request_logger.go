package scriba_chi

import (
	"net/http"
	"time"

	chim "github.com/go-chi/chi/v5/middleware"

	"github.com/ams-tech-fin/scriba"
)

type responseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(p []byte) (int, error) {
	if rw.status == 0 {
		rw.status = http.StatusOK
	}
	n, err := rw.ResponseWriter.Write(p)
	rw.bytes += n
	return n, err
}

// RequestLogger cria um middleware do chi usando scriba.
func RequestLogger(base *scriba.Logger) func(next http.Handler) http.Handler {
	if base == nil {
		panic("scriba_chi: base logger cannot be nil")
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			reqID := chim.GetReqID(r.Context())

			reqLogger := base.WithFields(
				scriba.F("http_method", r.Method),
				scriba.F("http_path", r.URL.Path),
				scriba.F("http_host", r.Host),
				scriba.F("remote_addr", r.RemoteAddr),
				scriba.F("user_agent", r.UserAgent()),
			)

			if reqID != "" {
				reqLogger = reqLogger.WithFields(scriba.F("request_id", reqID))
			}

			ctx := WithLogger(r.Context(), reqLogger)
			r = r.WithContext(ctx)

			rw := &responseWriter{ResponseWriter: w}

			next.ServeHTTP(rw, r)

			duration := time.Since(start)

			reqLogger.Info(ctx, "http_request",
				scriba.F("status", rw.status),
				scriba.F("bytes", rw.bytes),
				scriba.F("duration_ms", duration.Milliseconds()),
			)
		})
	}
}
