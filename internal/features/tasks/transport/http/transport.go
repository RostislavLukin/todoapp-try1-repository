package taskstransporthttp

import (
	"context"
	"net/http"
	"todoapp-try1/internal/core/domain"
	httpserver "todoapp-try1/internal/core/transport/http/server"
)

type TasksHTTPHandler struct {
	tasksService TasksService
}

func NewTasksHTTPHandler(usersService TasksService) *TasksHTTPHandler {
	return &TasksHTTPHandler{
		tasksService: usersService,
	}
}

type TasksService interface {
	CreateTask(
		ctx context.Context,
		task domain.Task,
	) (domain.Task, error)

	GetTasks(
		ctx context.Context,
		authorUserID *int,
		limit *int,
		offset *int,
	) ([]domain.Task, error)

	GetTask(
		ctx context.Context,
		taskID int,
	) (domain.Task, error)

	DeleteTask(
		ctx context.Context,
		taskID int,
	) error

	PatchTask(
		ctx context.Context,
		id int,
		task domain.TaskPatch,
	) (domain.Task, error)
}

func (h *TasksHTTPHandler) Routes() []httpserver.Route {
	return []httpserver.Route{
		{
			Path:    "/tasks",
			Method:  http.MethodPost,
			Handler: h.CreateTask,
		},
		{
			Path:    "/tasks",
			Method:  http.MethodGet,
			Handler: h.GetTasks,
		},
		{
			Path:    "/tasks/{id}",
			Method:  http.MethodGet,
			Handler: h.GetTask,
		},
		{
			Path:    "/tasks/{id}",
			Method:  http.MethodDelete,
			Handler: h.DeleteTask,
		},
		{
			Path:    "/tasks/{id}",
			Method:  http.MethodPatch,
			Handler: h.PatchTask,
		},
	}
}
