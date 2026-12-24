package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"example.com/review/internal/review/biz/v1/task"
	"example.com/review/internal/review/model"
)

type problem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type response struct {
	ID       string       `json:"id"`
	Status   model.Status `json:"status"`
	Revision uint64       `json:"revision"`
}

// New requires an identity resolver backed by trusted authentication.
func New(svc *task.Service, identity func(*http.Request) string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/tasks/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		owner := identity(r)
		if owner == "" {
			write(w, http.StatusUnauthorized, problem{Code: "Unauthorized", Message: "sign in required"})
			return
		}
		item, err := svc.Cancel(r.Context(), owner, r.PathValue("id"))
		switch {
		case errors.Is(err, model.ErrNotFound):
			write(w, http.StatusNotFound, problem{Code: "NotFound.Task", Message: "task not found"})
		case errors.Is(err, task.ErrConflict):
			write(w, http.StatusConflict, problem{Code: "Conflict.TaskState", Message: "task cannot be cancelled"})
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			write(w, http.StatusRequestTimeout, problem{Code: "RequestInterrupted", Message: "request interrupted"})
		case err != nil:
			slog.ErrorContext(r.Context(), "failed to cancel task", "error", err)
			write(w, http.StatusInternalServerError, problem{Code: "Internal", Message: "request failed"})
		default:
			write(w, http.StatusOK, response{ID: item.ID, Status: item.Status, Revision: item.Revision})
		}
	})
	return mux
}

func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}
