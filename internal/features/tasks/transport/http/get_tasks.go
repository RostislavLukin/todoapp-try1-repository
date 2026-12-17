package taskstransporthttp

import (
	"fmt"
	"net/http"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/request"
	"todoapp-try1/internal/core/transport/http/response"
)

type GetTasksResponse []TaskResponse

func (h *TasksHTTPHandler) GetTasks(rw http.ResponseWriter, r *http.Request) {
	log := logger.FromContext(r.Context())
	responseHandler := response.NewHTTPResponseHandler(rw, log)
	// incoming: /tasks?{userID}&limit=3&offset=1

	userID, limit, offset, err := getUserIDLimitOffsetQueryParam(r)
	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get 'userID/limit/offset' query params",
			err,
		)
		return
	}

	tasks, err := h.tasksService.GetTasks(
		r.Context(),
		userID,
		limit,
		offset,
	)

	if err != nil {
		responseHandler.ErrorResponse(
			"get tasks from service",
			err,
		)
		return
	}

	response := GetTasksResponse(tasksDTOFromDomains(tasks))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func getUserIDLimitOffsetQueryParam(r *http.Request) (*int, *int, *int, error) {

	const (
		limitQueryParam  = "limit"
		offsetQueryParam = "offset"
		userIDQueryParam = "author_user_id"
	)

	userID, err := request.GetIntQueryParam(r, userIDQueryParam)

	if err != nil {
		return nil, nil, nil, fmt.Errorf(
			"get 'userID' query param: %w",
			err,
		)
	}

	limit, err := request.GetIntQueryParam(r, limitQueryParam)

	if err != nil {
		return nil, nil, nil, fmt.Errorf(
			"get 'limit' query param: %w",
			err,
		)
	}

	offset, err := request.GetIntQueryParam(r, offsetQueryParam)

	if err != nil {
		return nil, nil, nil, fmt.Errorf(
			"get 'offset' query param: %w",
			err,
		)
	}

	return userID, limit, offset, nil
}
