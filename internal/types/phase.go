package types

import (
	"time"

	"github.com/google/uuid"
)

type PhaseStatus string

const (
	PhaseStatusDraft     PhaseStatus = "draft"
	PhaseStatusActive    PhaseStatus = "active"
	PhaseStatusCompleted PhaseStatus = "completed"
)

type Phase struct {
	Id          uuid.UUID   `json:"id"`
	DomainId    uuid.UUID   `json:"domainId"`
	Index       int         `json:"index"`
	Description string      `json:"description"`
	Status      PhaseStatus `json:"status"`
	StartDate   time.Time   `json:"startDate"`
	EndDate     time.Time   `json:"endDate"`
	NumTasks       int         `json:"numTasks"`
	DraftTasks     []uuid.UUID `json:"draftTasks"`
	ActiveTasks    []uuid.UUID `json:"activeTasks"`
	CompletedTasks []uuid.UUID `json:"completedTasks"`
}

type PhaseSpec struct {
	DomainId    uuid.UUID `json:"domainId"`
	Description string    `json:"description"`
	StartDate   time.Time `json:"startDate"`
	EndDate     time.Time `json:"endDate"`
}

func (p *Phase) GetType() string {
	return "phases"
}

func (p *Phase) GetId() uuid.UUID {
	return p.Id
}
