package statistics_transport_http

import (
	"context"
	"net/http"
	"time"
	"todoapp-try1/internal/core/domain"
	httpserver "todoapp-try1/internal/core/transport/http/server"
)

/*
	просмотр задач:
	 - по системе
	 - по пользователям
	 - по времени (с дата по дата)

	- создано
	- выполнено
	- процент выполненых
	- среднее время выполненых задач
*/

type StatisticsHTTPHandler struct {
	statisticsService StatisticsService
}

func NewStatisticsHTTPHandler(
	statisticsService StatisticsService,
) *StatisticsHTTPHandler {
	return &StatisticsHTTPHandler{
		statisticsService: statisticsService,
	}
}

type StatisticsService interface {
	GetStatistics(
		ctx context.Context,
		userID *int,
		from *time.Time,
		to *time.Time,
	) (domain.Statistics, error)
}

func (h *StatisticsHTTPHandler) Routes() []httpserver.Route {
	return []httpserver.Route{
		{
			Path:    "/statistics",
			Method:  http.MethodGet,
			Handler: h.GetStatistics,
		},
	}
}
