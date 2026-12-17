package middleware

import (
	"fmt"
	"net/http"
	"todoapp-try1/internal/core/logger"
)

func Dummy(s string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {

			log := logger.FromContext(r.Context())

			log.Debug(fmt.Sprintf("-> before: %s", s))

			next.ServeHTTP(rw, r)

			log.Debug(fmt.Sprintf("<- after: %s", s))
		})
	}
}
