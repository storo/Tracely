package middleware

import (
	"net/http"

	"github.com/storo/tracely/internal/api/rest"
)

// Recovery is a middleware that recovers from panics and returns a 500 error.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Re-panic for http.ErrAbortHandler (used by net/http for connection hijacking)
				if err == http.ErrAbortHandler {
					panic(err)
				}

				// Return 500 for other panics
				rest.InternalError(w, "Internal server error")
			}
		}()

		next.ServeHTTP(w, r)
	})
}
