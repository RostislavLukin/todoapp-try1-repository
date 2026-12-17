package taskstransporthttp

import (
	"net/http"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/request"
	"todoapp-try1/internal/core/transport/http/response"
)

type CreateTaskRequest struct {
	Title        string  `json:"title" validate:"required=true,min=1,max=100"`
	Description  *string `json:"description" validate:"omitempty,min=1,max=1000"`
	AuthorUserID int     `json:"author_user_id" validate:"required=true"`
}

type CreateTaskResponse TaskResponse

func (h *TasksHTTPHandler) CreateTask(rw http.ResponseWriter, r *http.Request) {
	log := logger.FromContext(r.Context())
	responseHandler := response.NewHTTPResponseHandler(rw, log)

	var req CreateTaskRequest

	if err := request.DecodeAndValidateRequest(r, &req); err != nil {
		responseHandler.ErrorResponse(
			"failed to decore or validate request",
			err,
		)
		return
	}

	createdTask, err := h.tasksService.CreateTask(
		r.Context(),
		taskDomainFromDTO(req),
	)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to create task",
			err,
		)
		return
	}

	response := CreateTaskResponse(taskDTOFromDomain(createdTask))

	responseHandler.JSONResponse(response, http.StatusCreated)
}
