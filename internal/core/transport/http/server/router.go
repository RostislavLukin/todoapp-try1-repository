package httpserver

import (
	"fmt"
	"net/http"
)

type APIVersion string

var (
	APIVersion1 = APIVersion("v1")
	APIVersion2 = APIVersion("v2")
	APIVersion3 = APIVersion("v3")
)

type APIVersionRouter struct {
	mux *http.ServeMux
}

func NewApiVersionRouter() *APIVersionRouter {
	return &APIVersionRouter{
		mux: http.NewServeMux(),
	}
}

func (r *APIVersionRouter) RegisterRoutes(routes ...Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)

		r.mux.Handle(
			pattern,
			route.Handler,
		)
	}

}
