package tasksservice

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
)

func (s *TasksService) PatchTask(
	ctx context.Context,
	taskID int,
	taskPatch domain.TaskPatch,
) (domain.Task, error) {
	task, err := s.tasksService.GetTask(ctx, taskID)

	if err != nil {
		return domain.Task{}, fmt.Errorf(
			"get task: %w",
			err,
		)
	}

	if err := task.ApplyPatch(taskPatch); err != nil {
		return domain.Task{}, fmt.Errorf(
			"apply patch task: %w",
			err,
		)
	}

	patchedTask, err := s.tasksService.PatchTask(ctx, taskID, task)

	if err != nil {
		return domain.Task{}, fmt.Errorf(
			"patch task: %w",
			err,
		)
	}

	return patchedTask, nil
}
