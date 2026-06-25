package types

import "github.com/google/uuid"

type Domain struct {
	Id          uuid.UUID   `json:"id"`
	Code        string      `json:"code"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	BgColor     string      `json:"bgColor"`
	FgColor     string      `json:"fgColor"`
	Phases      []uuid.UUID `json:"phases"`
	NumTasks    int         `json:"numTasks"`
	DraftTasks  []uuid.UUID `json:"draftTasks"`
	ActiveTasks []uuid.UUID `json:"activeTasks"`
}

type DomainSpec struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	BgColor     string `json:"bgColor"`
	FgColor     string `json:"fgColor"`
}

func (d *Domain) GetType() string {
	return "domains"
}

func (d *Domain) GetId() uuid.UUID {
	return d.Id
}
