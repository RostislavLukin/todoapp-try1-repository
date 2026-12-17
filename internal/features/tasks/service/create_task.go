package tasksservice

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
)

func (s *TasksService) CreateTask(
	ctx context.Context,
	task domain.Task,
) (domain.Task, error) {
	if err := task.Validate(); err != nil {
		return domain.Task{}, fmt.Errorf(
			"task domain validate: %w",
			err,
		)
	}

	createdTask, err := s.tasksService.CreateTask(ctx, task)
	if err != nil {
		return domain.Task{}, fmt.Errorf("create task repository: %w", err)
	}

	return createdTask, nil
}
