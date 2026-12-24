package store

import (
	"context"
	"sync"

	"example.com/review/internal/review/model"
)

type Memory struct {
	mu    sync.Mutex
	tasks map[string]model.Task
}

func NewMemory(seed ...model.Task) *Memory {
	tasks := make(map[string]model.Task, len(seed))
	for _, item := range seed {
		tasks[item.ID] = item
	}
	return &Memory{tasks: tasks}
}

// UpdateStatus runs decide under the lock. It must not block or perform I/O.
func (m *Memory) UpdateStatus(ctx context.Context, owner, id string, decide func(model.Status) (model.Status, error)) (model.Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return model.Task{}, err
	}
	item, ok := m.tasks[id]
	if !ok || item.Owner != owner {
		return model.Task{}, model.ErrNotFound
	}
	next, err := decide(item.Status)
	if err != nil {
		return model.Task{}, err
	}
	if item.Status != next {
		item.Status = next
		item.Revision++
		m.tasks[id] = item
	}
	return item, nil
}
