package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"example.com/review/internal/review/biz/v1/task"
	"example.com/review/internal/review/handler"
	"example.com/review/internal/review/model"
	"example.com/review/internal/review/store"
)

func TestCancelHTTP(t *testing.T) {
	db := store.NewMemory(
		model.Task{ID: "a", Owner: "alice", Status: model.Running},
		model.Task{ID: "b", Owner: "bob", Status: model.Running},
		model.Task{ID: "c", Owner: "alice", Status: model.Completed},
	)
	h := handler.New(task.New(db), func(*http.Request) string { return "alice" })
	success := map[string]any{"id": "a", "status": "cancelled", "revision": float64(1)}
	missing := map[string]any{"code": "NotFound.Task", "message": "task not found"}
	for _, tc := range []struct {
		name, id string
		status   int
		body     map[string]any
	}{
		{"cancel", "a", 200, success},
		{"replay", "a", 200, success},
		{"other owner", "b", 404, missing},
		{"absent", "unknown", 404, missing},
		{"completed", "c", 409, map[string]any{"code": "Conflict.TaskState", "message": "task cannot be cancelled"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/tasks/"+tc.id+"/cancel", nil)
			req.Header.Set("X-Owner", "bob")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tc.status || rec.Header().Get("Content-Type") != "application/json" || !reflect.DeepEqual(body, tc.body) {
				t.Fatalf("response = %d %v %s", rec.Code, rec.Header(), rec.Body)
			}
		})
	}
}

func TestAnonymousCannotCancel(t *testing.T) {
	h := handler.New(task.New(store.NewMemory()), func(*http.Request) string { return "" })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/tasks/a/cancel", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestCancelledRequest(t *testing.T) {
	h := handler.New(task.New(store.NewMemory()), func(*http.Request) string { return "alice" })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/tasks/a/cancel", nil).WithContext(ctx))
	if rec.Code != http.StatusRequestTimeout {
		t.Fatalf("status = %d", rec.Code)
	}
}
