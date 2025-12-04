package scriba_chi

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/ams-tech-fin/scriba"
)

// Recoverer captura panic e loga via scriba.
func Recoverer(base *scriba.Logger) func(next http.Handler) http.Handler {
	if base == nil {
		panic("scriba-chi: base logger cannot be nil")
	}

	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger := FromCtx(r.Context(), base)

					err := fmt.Errorf("panic: %v", rec)
					logger.Error(r.Context(), "panic_recovered", err,
						scriba.F("http_method", r.Method),
						scriba.F("http_path", r.URL.Path),
						scriba.F("stacktrace", string(debug.Stack())),
					)

					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(w, r)
		}

		return http.HandlerFunc(fn)
	}
}
