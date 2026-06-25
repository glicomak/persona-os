package types

import (
	"time"

	"github.com/google/uuid"
)

type TaskStatus string

const (
	TaskStatusDraft     TaskStatus = "draft"
	TaskStatusActive    TaskStatus = "active"
	TaskStatusCompleted TaskStatus = "completed"
)

type Task struct {
	Id          uuid.UUID  `json:"id"`
	PhaseId     uuid.UUID  `json:"phaseId"`
	Index       int        `json:"index"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	StartDate   time.Time  `json:"startDate"`
	EndDate     time.Time  `json:"endDate"`
}

type TaskSpec struct {
	PhaseId     uuid.UUID  `json:"phaseId"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	StartDate   time.Time  `json:"startDate"`
	EndDate     time.Time  `json:"endDate"`
}

func (t *Task) GetType() string {
	return "tasks"
}

func (t *Task) GetId() uuid.UUID {
	return t.Id
}
