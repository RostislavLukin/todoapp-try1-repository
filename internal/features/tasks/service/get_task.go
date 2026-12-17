package tasksservice

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
)

func (s *TasksService) GetTask(
	ctx context.Context,
	taskID int,
) (domain.Task, error) {
	task, err := s.tasksService.GetTask(ctx, taskID)

	if err != nil {
		return domain.Task{}, fmt.Errorf("get user from repository: %w", err)
	}

	return task, nil
}
