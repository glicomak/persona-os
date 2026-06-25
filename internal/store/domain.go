package store

import (
	"os"
	"persona-os/internal/types"
	"strings"

	"github.com/google/uuid"
)

func CreateDomain(spec types.DomainSpec) *types.Domain {
	domain := &types.Domain{
		Id:          uuid.New(),
		Code:        spec.Code,
		Name:        spec.Name,
		Description: spec.Description,
		BgColor:     spec.BgColor,
		FgColor:     spec.FgColor,
		Phases:      []uuid.UUID{},
		NumTasks:    0,
		DraftTasks:  []uuid.UUID{},
		ActiveTasks: []uuid.UUID{},
	}
	Save(domain)
	return domain
}

func GetAllDomains() []types.Domain {
	domains := []types.Domain{}
	files, err := os.ReadDir(getPath("domains"))
	if err != nil {
		panic(err)
	}
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".json") {
			continue
		}
		id, err := uuid.Parse(strings.TrimSuffix(file.Name(), ".json"))
		if err != nil {
			continue
		}
		domain := Load(&types.Domain{Id: id})
		domains = append(domains, *domain)
	}
	return domains
}

func GetDomain(id string) *types.Domain {
	domain := &types.Domain{Id: uuid.MustParse(id)}
	Load(domain)
	return domain
}

func UpdateDomain(id string, spec types.DomainSpec) *types.Domain {
	domain := GetDomain(id)
	if domain == nil {
		return nil
	}
	domain.Code = spec.Code
	domain.Name = spec.Name
	domain.Description = spec.Description
	domain.BgColor = spec.BgColor
	domain.FgColor = spec.FgColor
	Save(domain)
	return domain
}
