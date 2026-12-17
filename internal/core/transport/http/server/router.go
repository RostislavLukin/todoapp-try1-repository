package httpserver

import (
	"fmt"
	"net/http"
	"todoapp-try1/internal/core/transport/http/middleware"
)

type APIVersion string

var (
	APIVersion1 = APIVersion("v1")
	APIVersion2 = APIVersion("v2")
	APIVersion3 = APIVersion("v3")
)

type APIVersionRouter struct {
	mux        *http.ServeMux
	apiVersion APIVersion
	middleware []middleware.Middleware
}

func NewApiVersionRouter(
	apiVersion APIVersion,
	mid ...middleware.Middleware,
) *APIVersionRouter {
	return &APIVersionRouter{
		mux:        http.NewServeMux(),
		apiVersion: apiVersion,
		middleware: mid,
	}
}

func (r *APIVersionRouter) WithMiddleware() http.Handler {
	return middleware.ChainMiddleware(
		r.mux,
		r.middleware...,
	)
}

func (r *APIVersionRouter) RegisterRoutes(routes ...[]Route) {
	for _, routeArr := range routes {
		for _, route := range routeArr {
			pattern := fmt.Sprintf("%s %s", route.Method, route.Path)
			r.mux.Handle(
				pattern,
				route.WithMiddleware(),
			)
		}
	}

}
