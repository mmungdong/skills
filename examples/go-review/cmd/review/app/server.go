package app

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"example.com/review/internal/review/biz/v1/task"
	"example.com/review/internal/review/handler"
	"example.com/review/internal/review/model"
	"example.com/review/internal/review/store"
)

// Run serves disposable data with a fixed demo identity.
func Run(ctx context.Context, addr string) error {
	db := store.NewMemory(
		model.Task{ID: "demo", Owner: "alice", Status: model.Running},
		model.Task{ID: "done", Owner: "alice", Status: model.Completed},
		model.Task{ID: "private", Owner: "bob", Status: model.Running},
	)
	server := &http.Server{
		Addr:              addr,
		Handler:           handler.New(task.New(db), func(*http.Request) string { return "alice" }),
		ReadHeaderTimeout: 3 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return err
	}
	slog.Info("listening", "address", listener.Addr().String())
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		drain, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := server.Shutdown(drain)
		if err != nil {
			err = errors.Join(err, server.Close())
		}
		if serveErr := <-stopped; !errors.Is(serveErr, http.ErrServerClosed) {
			return errors.Join(err, serveErr)
		}
		return err
	}
}
