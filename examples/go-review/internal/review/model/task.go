package model

import "errors"

var ErrNotFound = errors.New("task not found")

type Status string

const (
	Running   Status = "running"
	Completed Status = "completed"
	Cancelled Status = "cancelled"
)

type Task struct {
	ID       string
	Owner    string
	Status   Status
	Revision uint64
}
