package domain

import (
	"fmt"
	"time"
	errorsgo "todoapp-try1/internal/core/errors.go"
)

type Task struct {
	ID           int
	Version      int
	Title        string
	Description  *string
	Created_at   time.Time
	Completed_at *time.Time
	Completed    bool
	AuthorUserID int
}

func NewTask(
	id int,
	version int,
	title string,
	desc *string,
	created_at time.Time,
	completed_at *time.Time,
	completed bool,
	authorUserID int,
) Task {
	return Task{
		ID:           id,
		Version:      version,
		Title:        title,
		Description:  desc,
		Created_at:   created_at,
		Completed_at: completed_at,
		Completed:    completed,
		AuthorUserID: authorUserID,
	}
}

func NewTaskUninitialized(
	title string,
	description *string,
	authorUserID int,
) Task {
	return NewTask(
		uninitializedID,
		uninitializedVersion,
		title,
		description,
		time.Now(),
		nil,
		false,
		authorUserID,
	)
}

type TaskPatch struct {
	Title       Nullable[string]
	Description Nullable[string]
	Completed   Nullable[bool]
}

func NewTaskPatch(
	title Nullable[string],
	description Nullable[string],
	completed Nullable[bool],
) TaskPatch {

	return TaskPatch{
		Title:       title,
		Description: description,
		Completed:   completed,
	}
}

func (t *TaskPatch) Validate() error {
	if t.Title.Set && t.Title.Value == nil {
		return fmt.Errorf(
			"Task 'Title' can't be patched to null: %w",
			errorsgo.ErrInvalidArgument,
		)
	}

	if t.Completed.Set && t.Completed.Value == nil {
		return fmt.Errorf(
			"Task 'Completed' can't be patcher to null: %w",
			errorsgo.ErrInvalidArgument,
		)
	}

	return nil
}

func (t *Task) ApplyPatch(patch TaskPatch) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf(
			"task patch validate: %w",
			err,
		)
	}

	tmp := *t

	if patch.Completed.Set && *patch.Completed.Value {
		tmp.Completed = true
		now := time.Now()
		tmp.Completed_at = &now
	}

	if patch.Completed.Set && !*patch.Completed.Value {
		tmp.Completed = false
		tmp.Completed_at = nil
	}

	if patch.Title.Set {
		tmp.Title = *patch.Title.Value
	}

	if patch.Description.Set {
		tmp.Description = patch.Description.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf(
			"validate patched task: %w",
			err,
		)
	}

	*t = tmp

	return nil
}

func (t *Task) CompletionDuration() *time.Duration {
	if !t.Completed {
		return nil
	}

	if t.Completed_at == nil {
		return nil
	}

	duration := t.Completed_at.Sub(t.Created_at)
	return &duration
}

func (t *Task) Validate() error {
	titleLength := len([]rune(t.Title))
	if titleLength < 1 || titleLength > 100 {
		return fmt.Errorf(
			"'title' length must be between 1 and 100 symbols: %w",
			errorsgo.ErrInvalidArgument,
		)
	}

	if t.Description != nil {
		descriptionLength := len([]rune(*t.Description))
		if descriptionLength < 1 || descriptionLength > 1000 {
			return fmt.Errorf(
				"'description' length must be between 1 and 1000 symbols: %w",
				errorsgo.ErrInvalidArgument,
			)
		}
	}

	if t.Completed == true {
		if t.Completed_at == nil {
			return fmt.Errorf(
				"'Completed_at' can't be 'nil' if 'Completed'='true': %w",
				errorsgo.ErrInvalidArgument,
			)
		}
		if t.Completed_at.Before(t.Created_at) {
			return fmt.Errorf(
				"'Completed_at' can't be befor 'Created_at': %w",
				errorsgo.ErrInvalidArgument,
			)
		}
	} else {
		if t.Completed_at != nil {
			return fmt.Errorf(
				"'Completed_at' must be 'nil' if 'Completed'='false': %w",
				errorsgo.ErrInvalidArgument,
			)
		}
	}

	return nil
}
