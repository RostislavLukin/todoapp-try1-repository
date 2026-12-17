package taskstransporthttp

import (
	"net/http"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/request"
	"todoapp-try1/internal/core/transport/http/response"
)

func (h *TasksHTTPHandler) DeleteTask(rw http.ResponseWriter, r *http.Request) {
	log := logger.FromContext(r.Context())
	responseHandler := response.NewHTTPResponseHandler(rw, log)

	taskID, err := request.GetIntPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to delete task",
			err,
		)
		return
	}

	if err := h.tasksService.DeleteTask(r.Context(), taskID); err != nil {
		responseHandler.ErrorResponse(
			"failed to delete task",
			err,
		)
		return
	}

	responseHandler.NoContentResponse()
}
