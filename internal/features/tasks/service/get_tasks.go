package tasksservice

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
	errorsgo "todoapp-try1/internal/core/errors.go"
)

func (s *TasksService) GetTasks(
	ctx context.Context,
	authorUserID *int,
	limit *int,
	offset *int,
) ([]domain.Task, error) {
	if limit != nil && *limit < 0 {
		return nil, fmt.Errorf(
			"'limit' must be non-negative: %w",
			errorsgo.ErrInvalidArgument,
		)
	}

	if offset != nil && *offset < 0 {
		return nil, fmt.Errorf(
			"'offset' must be non negative: %w",
			errorsgo.ErrInvalidArgument,
		)
	}

	tasks, err := s.tasksService.GetTasks(
		ctx,
		authorUserID,
		limit,
		offset,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"get tasks from repository: %w",
			err,
		)
	}

	return tasks, nil
}
