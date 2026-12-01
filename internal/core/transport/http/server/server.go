package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/middleware"
)

type HTTPServer struct {
	mux        *http.ServeMux
	log        *logger.Logger
	config     Config
	middleware []middleware.Middleware
}

func NewHTTPServer(
	config Config,
	log *logger.Logger,
	mid ...middleware.Middleware,
) *HTTPServer {
	return &HTTPServer{
		mux:        http.NewServeMux(),
		log:        log,
		config:     config,
		middleware: mid,
	}
}

func (s *HTTPServer) RegisterAPIRouters(
	apiVersion APIVersion,
	routers ...*APIVersionRouter,
) {
	for _, router := range routers {
		prefix := "/api/" + string(apiVersion)

		s.mux.Handle(
			prefix+"/",
			http.StripPrefix(prefix, router.mux),
		)
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	mux := middleware.ChainMiddleware(s.mux, s.middleware)
	server := http.Server{
		Addr:    s.config.Addr,
		Handler: mux,
	}
	ch := make(chan error, 1)

	go func() {
		defer close(ch)
		s.log.Debug("Start HTTP server...")
		err := server.ListenAndServe()
		if !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		return fmt.Errorf("listen and serve HTTP error: %w", err)
	case <-ctx.Done():
		s.log.Debug("Shutdown HTTP server...")
		ctx, cancel := context.WithTimeout(
			context.Background(),
			s.config.ShutdownTimeout,
		)

		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			return fmt.Errorf("Shutdown HTTP server: %w", err)
		}

		s.log.Debug("HTTP server stopped")
	}

	return nil
}
