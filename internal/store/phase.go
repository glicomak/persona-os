package store

import (
	"persona-os/internal/types"

	"github.com/google/uuid"
)

func CreatePhase(spec types.PhaseSpec) *types.Phase {
	phaseId := uuid.New()

	domain := GetDomain(spec.DomainId.String())
	if domain == nil {
		return nil
	}
	domain.Phases = append(domain.Phases, phaseId)
	Save(domain)

	phase := &types.Phase{
		Id:          phaseId,
		DomainId:    spec.DomainId,
		Index:       len(domain.Phases),
		Description: spec.Description,
		Status:      types.PhaseStatusDraft,
		StartDate:   spec.StartDate,
		EndDate:     spec.EndDate,
		NumTasks:       0,
		DraftTasks:     []uuid.UUID{},
		ActiveTasks:    []uuid.UUID{},
		CompletedTasks: []uuid.UUID{},
	}
	Save(phase)
	return phase
}

func GetPhase(id string) *types.Phase {
	phase := &types.Phase{Id: uuid.MustParse(id)}
	Load(phase)
	return phase
}

func GetPhases(domainId string) []types.Phase {
	domain := GetDomain(domainId)
	if domain == nil {
		return []types.Phase{}
	}

	phases := []types.Phase{}
	for _, phaseId := range domain.Phases {
		phase := GetPhase(phaseId.String())
		if phase == nil {
			continue
		}
		phases = append(phases, *phase)
	}
	return phases
}

func UpdatePhase(id string, spec types.PhaseSpec) *types.Phase {
	phase := GetPhase(id)
	if phase == nil {
		return nil
	}
	phase.Description = spec.Description
	phase.StartDate = spec.StartDate
	phase.EndDate = spec.EndDate
	Save(phase)
	return phase
}
