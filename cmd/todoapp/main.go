package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	core_config "todoapp-try1/internal/core/config"
	"todoapp-try1/internal/core/logger"
	pgxpool "todoapp-try1/internal/core/repository/postgres/pgx"
	"todoapp-try1/internal/core/transport/http/middleware"
	httpserver "todoapp-try1/internal/core/transport/http/server"
	taskspostgres "todoapp-try1/internal/features/tasks/repository"
	tasksservice "todoapp-try1/internal/features/tasks/service"
	taskstransporthttp "todoapp-try1/internal/features/tasks/transport/http"
	userspostgres "todoapp-try1/internal/features/users/repository/postgres"
	usersservice "todoapp-try1/internal/features/users/service"
	userstransporthttp "todoapp-try1/internal/features/users/transport/http"

	"go.uber.org/zap"
)

func main() {
	cfg := core_config.NewConfigMust()
	time.Local = cfg.TimeZone
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	defer cancel()

	log, err := logger.NewLogger(
		logger.NewConfigMust(),
	)

	if err != nil {
		fmt.Println("failed get logger: %s", err.Error())
		os.Exit(1)
	}

	defer log.Close()

	log.Debug("application time zone", zap.Any("zone", time.Local))

	log.Debug("Initializing todo application layers...")

	connPool, err := pgxpool.NewPool(
		pgxpool.NewConfigMust(),
		ctx,
	)

	if err != nil {
		log.Debug("failed initializing connPool layer", zap.Error(err))
		os.Exit(1)
	}

	log.Debug("initializing feature", zap.String("feature", "users"))

	usersRepo := userspostgres.NewUsersRepository(connPool)
	usersService := usersservice.NewUsersService(usersRepo)
	usersTransport := userstransporthttp.NewUsersHTTPHandler(usersService)

	log.Debug("initializing feature", zap.String("feature", "tasks"))

	tasksRepo := taskspostgres.NewTasksRepository(connPool)
	tasksService := tasksservice.NewTasksService(tasksRepo)
	tasksTransport := taskstransporthttp.NewTasksHTTPHandler(tasksService)

	log.Debug("Initializing HTTP server routing...")

	usersRoutes := usersTransport.Routes()
	tasksRoutes := tasksTransport.Routes()

	apiVersionRouterV1 := httpserver.NewApiVersionRouter(
		httpserver.APIVersion1,
	)

	// Example of usage apiVersionRouterV2 with separate Middlewares
	// apiVersionRouterV2 := httpserver.NewApiVersionRouter(
	// 	httpserver.APIVersion2,
	// 	middleware.Dummy("api version v2 middleware"),
	// )

	apiVersionRouterV1.RegisterRoutes(usersRoutes, tasksRoutes)
	// apiVersionRouterV2.RegisterRoutes(usersRoutes...)

	log.Debug("Initializing HTTP server...")

	httpServer := httpserver.NewHTTPServer(
		httpserver.NewConfigMust(),
		log,
		middleware.RequestID(),
		middleware.Logger(log),
		middleware.Trace(),
		middleware.Panic(),
	)

	log.Debug("Registering API version routers in HTTP server...")

	httpServer.RegisterAPIRouters(
		apiVersionRouterV1,
		// apiVersionRouterV2,
	)

	if err := httpServer.Run(ctx); err != nil {
		log.Debug("Failed run HTTP server: %w", zap.Error(err))
	}

}
