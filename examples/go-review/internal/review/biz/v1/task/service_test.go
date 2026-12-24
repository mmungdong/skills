package task

import (
	"errors"
	"testing"

	"example.com/review/internal/review/model"
)

func TestCancel(t *testing.T) {
	for _, tc := range []struct {
		name       string
		from, want model.Status
		err        error
	}{
		{"running", model.Running, model.Cancelled, nil},
		{"repeated", model.Cancelled, model.Cancelled, nil},
		{"already completed", model.Completed, model.Completed, ErrConflict},
		{"unknown status", "paused", "paused", ErrConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := cancel(tc.from)
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("got (%q, %v), want (%q, %v)", got, err, tc.want, tc.err)
			}
		})
	}
}
