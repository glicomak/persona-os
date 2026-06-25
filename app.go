package main

import (
	"context"
	"persona-os/internal/store"
	"persona-os/internal/types"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) CreateDomain(spec types.DomainSpec) *types.Domain {
	return store.CreateDomain(spec)
}

func (a *App) GetDomain(id string) *types.Domain {
	return store.GetDomain(id)
}

func (a *App) GetAllDomains() []types.Domain {
	return store.GetAllDomains()
}

func (a *App) UpdateDomain(id string, spec types.DomainSpec) *types.Domain {
	return store.UpdateDomain(id, spec)
}

func (a *App) CreatePhase(spec types.PhaseSpec) *types.Phase {
	return store.CreatePhase(spec)
}

func (a *App) GetPhase(id string) *types.Phase {
	return store.GetPhase(id)
}

func (a *App) GetPhases(domainId string) []types.Phase {
	return store.GetPhases(domainId)
}

func (a *App) UpdatePhase(id string, spec types.PhaseSpec) *types.Phase {
	return store.UpdatePhase(id, spec)
}

func (a *App) CreateTask(spec types.TaskSpec) *types.Task {
	return store.CreateTask(spec)
}

func (a *App) GetTask(id string) *types.Task {
	return store.GetTask(id)
}

func (a *App) GetTasks(phaseId string) []types.Task {
	return store.GetTasks(phaseId)
}

func (a *App) UpdateTask(id string, spec types.TaskSpec) *types.Task {
	return store.UpdateTask(id, spec)
}

func (a *App) SetTaskStatus(id string, status types.TaskStatus) *types.Task {
	return store.SetTaskStatus(id, status)
}

func (a *App) MoveTask(id string, newPhaseId string) *types.Task {
	return store.MoveTask(id, newPhaseId)
}

func (a *App) GetDataPath() string {
	return store.GetDataPath()
}

func (a *App) SetDataPath(path string) error {
	return store.SetDataPath(path)
}

func (a *App) GetLastRoute() string {
	return store.GetLastRoute()
}

func (a *App) SetLastRoute(route string) error {
	return store.SetLastRoute(route)
}

func (a *App) SelectDataDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "Select Data Directory",
		DefaultDirectory:     store.GetDataPath(),
		CanCreateDirectories: true,
	})
}
