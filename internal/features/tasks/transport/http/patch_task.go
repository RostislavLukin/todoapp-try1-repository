package taskstransporthttp

import (
	"fmt"
	"net/http"
	"todoapp-try1/internal/core/domain"
	errorsgo "todoapp-try1/internal/core/errors.go"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/request"
	"todoapp-try1/internal/core/transport/http/response"
	"todoapp-try1/internal/core/transport/http/types"
)

type PatchTaskRequest struct {
	Title       types.Nullable[string] `json:"title"`
	Description types.Nullable[string] `json:"description"`
	Completed   types.Nullable[bool]   `json:"completed"`
}

type PatchTaskResponse TaskResponse

func (h *TasksHTTPHandler) PatchTask(rw http.ResponseWriter, r *http.Request) {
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

	var req PatchTaskRequest

	if err := request.DecodeAndValidateRequest(r, &req); err != nil {
		responseHandler.ErrorResponse(
			"failed to decode or validate request",
			err,
		)
		return
	}

	taskPatch := taskPatchFromRequest(req)

	patchedTask, err := h.tasksService.PatchTask(
		r.Context(),
		taskID,
		taskPatch,
	)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to patch task",
			err,
		)
		return
	}

	response := PatchTaskResponse(taskDTOFromDomain(patchedTask))

	responseHandler.JSONResponse(response, http.StatusOK)

}

func taskPatchFromRequest(req PatchTaskRequest) domain.TaskPatch {
	return domain.NewTaskPatch(
		req.Title.ToDomain(),
		req.Description.ToDomain(),
		req.Completed.ToDomain(),
	)
}

func (r *PatchTaskRequest) Validate() error {
	if r.Title.Set && r.Title.Value == nil {
		return fmt.Errorf(
			"Task 'Title' cant't be null: %w",
			errorsgo.ErrInvalidArgument,
		)
	}

	if r.Title.Set {
		titleLength := len([]rune(*r.Title.Value))
		if titleLength < 1 || titleLength > 100 {
			return fmt.Errorf(
				"Task 'title' length='%d' must be between 1 and 100 symbols: %w",
				titleLength,
				errorsgo.ErrInvalidArgument,
			)
		}
	}

	if r.Description.Set && r.Description.Value != nil {
		descriptionLength := len([]rune(*r.Description.Value))
		if descriptionLength < 1 || descriptionLength > 1000 {
			return fmt.Errorf(
				"Task 'description' length='%d' must be between 1 and 1000 symbols: %w",
				descriptionLength,
				errorsgo.ErrInvalidArgument,
			)
		}
	}

	if r.Completed.Set && r.Completed.Value == nil {
		return fmt.Errorf(
			"Task 'completed' cant't be null: %w",
			errorsgo.ErrInvalidArgument,
		)
	}

	return nil
}
