package store_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"example.com/review/internal/review/biz/v1/task"
	"example.com/review/internal/review/model"
	"example.com/review/internal/review/store"
)

func TestConcurrentCancel(t *testing.T) {
	svc := task.New(store.NewMemory(model.Task{ID: "a", Owner: "alice", Status: model.Running, Revision: 7}))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got, err := svc.Cancel(context.Background(), "alice", "a")
			if err != nil || got.Status != model.Cancelled || got.Revision != 8 {
				t.Errorf("cancel = %+v, %v", got, err)
			}
		}()
	}
	close(start)
	wg.Wait()
}

func TestRejectedUpdatePreservesTask(t *testing.T) {
	original := model.Task{ID: "a", Owner: "alice", Status: model.Running, Revision: 7}
	db := store.NewMemory(original)
	svc := task.New(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.Cancel(ctx, "alice", "a"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context: %v", err)
	}
	if _, err := svc.Cancel(context.Background(), "bob", "a"); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("other owner: %v", err)
	}
	_, err := db.UpdateStatus(context.Background(), "alice", "a", func(model.Status) (model.Status, error) {
		return model.Completed, task.ErrConflict
	})
	if !errors.Is(err, task.ErrConflict) {
		t.Fatal(err)
	}
	got, err := db.UpdateStatus(context.Background(), "alice", "a", func(s model.Status) (model.Status, error) { return s, nil })
	if err != nil || got != original {
		t.Fatalf("after rejection = %+v, %v", got, err)
	}
}
