package taskstransporthttp

import (
	"net/http"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/request"
	"todoapp-try1/internal/core/transport/http/response"
)

type GetTaskResponse TaskResponse

func (h *TasksHTTPHandler) GetTask(rw http.ResponseWriter, r *http.Request) {
	log := logger.FromContext(r.Context())
	responseHandler := response.NewHTTPResponseHandler(rw, log)

	taskID, err := request.GetIntPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get 'taskID' path value",
			err,
		)
		return
	}

	task, err := h.tasksService.GetTask(r.Context(), taskID)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get task",
			err)
		return
	}

	response := GetTaskResponse(taskDTOFromDomain(task))

	responseHandler.JSONResponse(response, http.StatusOK)
}
