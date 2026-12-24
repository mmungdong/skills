package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"example.com/review/cmd/review/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	addr := os.Getenv("REVIEW_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	err := app.Run(ctx, addr)
	stop()
	if err != nil {
		slog.Error("failed to run review server", "error", err)
		os.Exit(1)
	}
}
