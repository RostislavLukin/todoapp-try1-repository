package tasksservice

import (
	"context"
	"todoapp-try1/internal/core/domain"
)

type TasksService struct {
	tasksService Repository
}

func NewTasksService(
	tasksService Repository,
) *TasksService {
	return &TasksService{
		tasksService: tasksService,
	}
}

type Repository interface {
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
		taskID int,
		taskPatch domain.Task,
	) (domain.Task, error)
}
