package task

import (
	"context"
	"errors"

	"example.com/review/internal/review/model"
)

var ErrConflict = errors.New("task cannot be cancelled")

// Store applies a status decision atomically within the owner's scope.
// A rejected or unchanged status leaves the revision untouched.
type Store interface {
	UpdateStatus(ctx context.Context, owner, id string, decide func(model.Status) (model.Status, error)) (model.Task, error)
}

type Service struct {
	store Store
}

func New(s Store) *Service {
	return &Service{store: s}
}

func (s *Service) Cancel(ctx context.Context, owner, id string) (model.Task, error) {
	return s.store.UpdateStatus(ctx, owner, id, cancel)
}

func cancel(status model.Status) (model.Status, error) {
	switch status {
	case model.Running, model.Cancelled:
		return model.Cancelled, nil
	default:
		return status, ErrConflict
	}
}
