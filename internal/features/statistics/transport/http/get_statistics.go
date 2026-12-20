package statistics_transport_http

import (
	"fmt"
	"net/http"
	"time"
	"todoapp-try1/internal/core/domain"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/request"
	"todoapp-try1/internal/core/transport/http/response"
)

type GetStatisticsResponse struct {
	TasksCreated               int      `json:"tasks_created"`
	TasksCompleted             int      `json:"tasks_completed"`
	TasksCompletedRate         *float64 `json:"tasks_completed_rate"`
	TasksAverageCompletionTime *string  `json:"tasks_average_completion_time"`
}

func (h *StatisticsHTTPHandler) GetStatistics(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(rw, log)

	userID, from, to, err := getUserIDFromToQueryParams(r)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get userID/from/to query params",
			err,
		)
		return
	}

	statistics, err := h.statisticsService.GetStatistics(
		ctx,
		userID,
		from,
		to,
	)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get statistics",
			err,
		)
		return
	}

	response := toDTOFromDomain(statistics)

	responseHandler.JSONResponse(response, http.StatusOK)
}

func toDTOFromDomain(statisticsDomain domain.Statistics) GetStatisticsResponse {
	var avgTime *string
	if statisticsDomain.TasksAverageCompletionTime != nil {
		duration := statisticsDomain.TasksAverageCompletionTime.String()
		avgTime = &duration

	}

	return GetStatisticsResponse{
		TasksCreated:               statisticsDomain.TasksCreated,
		TasksCompleted:             statisticsDomain.TasksCompleted,
		TasksCompletedRate:         statisticsDomain.TasksCompletedRate,
		TasksAverageCompletionTime: avgTime,
	}
}

func getUserIDFromToQueryParams(r *http.Request) (*int, *time.Time, *time.Time, error) {
	var (
		userIDQueryParamKey = "user_id"
		fromQueryParamKey   = "from"
		toQueryParamKey     = "to"
	)

	userID, err := request.GetIntQueryParam(r, userIDQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf(
			"get 'user_id' query param: %w",
			err,
		)
	}

	from, err := request.GetDateQueryParam(r, fromQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf(
			"get 'from' query param: %w",
			err,
		)
	}

	to, err := request.GetDateQueryParam(r, toQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf(
			"get 'to' query param: %w",
			err,
		)
	}

	return userID, from, to, nil
}
