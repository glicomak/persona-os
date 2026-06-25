package store

import (
	"persona-os/internal/types"

	"github.com/google/uuid"
)

func CreateTask(spec types.TaskSpec) *types.Task {
	taskId := uuid.New()
	status := normalizeTaskStatus(spec.Status)

	phase := GetPhase(spec.PhaseId.String())
	if phase == nil {
		return nil
	}
	phase.NumTasks++
	appendTaskByStatus(&phase.DraftTasks, &phase.ActiveTasks, &phase.CompletedTasks, taskId, status)
	Save(phase)

	domain := GetDomain(phase.DomainId.String())
	if domain == nil {
		return nil
	}
	domain.NumTasks++
	appendTaskByStatus(&domain.DraftTasks, &domain.ActiveTasks, nil, taskId, status)
	Save(domain)

	task := &types.Task{
		Id:          taskId,
		PhaseId:     spec.PhaseId,
		Index:       domain.NumTasks,
		Name:        spec.Name,
		Description: spec.Description,
		Status:      status,
		StartDate:   spec.StartDate,
		EndDate:     spec.EndDate,
	}
	Save(task)
	return task
}

func GetTask(id string) *types.Task {
	task := &types.Task{Id: uuid.MustParse(id)}
	Load(task)
	return task
}

func GetTasks(phaseId string) []types.Task {
	phase := GetPhase(phaseId)
	if phase == nil {
		return []types.Task{}
	}

	tasks := []types.Task{}
	for _, taskId := range phaseTaskIds(phase) {
		task := GetTask(taskId.String())
		if task == nil {
			continue
		}
		tasks = append(tasks, *task)
	}
	return tasks
}

func UpdateTask(id string, spec types.TaskSpec) *types.Task {
	task := GetTask(id)
	if task == nil {
		return nil
	}
	task.Name = spec.Name
	task.Description = spec.Description
	task.StartDate = spec.StartDate
	task.EndDate = spec.EndDate
	Save(task)
	return task
}

func SetTaskStatus(id string, status types.TaskStatus) *types.Task {
	task := GetTask(id)
	if task == nil {
		return nil
	}

	newStatus := normalizeTaskStatus(status)
	if task.Status == newStatus {
		return task
	}

	task.Status = newStatus
	Save(task)

	phase := GetPhase(task.PhaseId.String())
	if phase == nil {
		return task
	}
	moveTaskByStatus(&phase.DraftTasks, &phase.ActiveTasks, &phase.CompletedTasks, task.Id, newStatus)
	Save(phase)

	domain := GetDomain(phase.DomainId.String())
	if domain != nil {
		moveTaskByStatus(&domain.DraftTasks, &domain.ActiveTasks, nil, task.Id, newStatus)
		Save(domain)
	}

	return task
}

func MoveTask(id string, newPhaseId string) *types.Task {
	task := GetTask(id)
	if task == nil {
		return nil
	}

	newPhase := GetPhase(newPhaseId)
	if newPhase == nil {
		return nil
	}

	if task.PhaseId == newPhase.Id {
		return task
	}

	oldPhase := GetPhase(task.PhaseId.String())
	if oldPhase == nil {
		return nil
	}

	if oldPhase.DomainId != newPhase.DomainId {
		return nil
	}

	status := task.Status

	removeTaskFromLists(&oldPhase.DraftTasks, &oldPhase.ActiveTasks, &oldPhase.CompletedTasks, task.Id)
	oldPhase.NumTasks--
	Save(oldPhase)

	appendTaskByStatus(&newPhase.DraftTasks, &newPhase.ActiveTasks, &newPhase.CompletedTasks, task.Id, status)
	newPhase.NumTasks++
	Save(newPhase)

	task.PhaseId = newPhase.Id
	Save(task)

	return task
}

func normalizeTaskStatus(status types.TaskStatus) types.TaskStatus {
	if status == "" {
		return types.TaskStatusDraft
	}
	return status
}

func removeUUID(ids []uuid.UUID, id uuid.UUID) []uuid.UUID {
	result := ids[:0]
	for _, existing := range ids {
		if existing != id {
			result = append(result, existing)
		}
	}
	return result
}

func removeTaskFromLists(
	draftTasks *[]uuid.UUID,
	activeTasks *[]uuid.UUID,
	completedTasks *[]uuid.UUID,
	taskId uuid.UUID,
) {
	*draftTasks = removeUUID(*draftTasks, taskId)
	*activeTasks = removeUUID(*activeTasks, taskId)
	if completedTasks != nil {
		*completedTasks = removeUUID(*completedTasks, taskId)
	}
}

func appendTaskByStatus(
	draftTasks *[]uuid.UUID,
	activeTasks *[]uuid.UUID,
	completedTasks *[]uuid.UUID,
	taskId uuid.UUID,
	status types.TaskStatus,
) {
	switch normalizeTaskStatus(status) {
	case types.TaskStatusActive:
		*activeTasks = append(*activeTasks, taskId)
	case types.TaskStatusCompleted:
		if completedTasks != nil {
			*completedTasks = append(*completedTasks, taskId)
		}
	default:
		*draftTasks = append(*draftTasks, taskId)
	}
}

func moveTaskByStatus(
	draftTasks *[]uuid.UUID,
	activeTasks *[]uuid.UUID,
	completedTasks *[]uuid.UUID,
	taskId uuid.UUID,
	status types.TaskStatus,
) {
	removeTaskFromLists(draftTasks, activeTasks, completedTasks, taskId)
	appendTaskByStatus(draftTasks, activeTasks, completedTasks, taskId, status)
}

func phaseTaskIds(phase *types.Phase) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(phase.DraftTasks)+len(phase.ActiveTasks)+len(phase.CompletedTasks))
	ids = append(ids, phase.DraftTasks...)
	ids = append(ids, phase.ActiveTasks...)
	ids = append(ids, phase.CompletedTasks...)
	return ids
}
