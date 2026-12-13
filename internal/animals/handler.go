// Package animals реализует gRPC-сервис animals.
package animals

import (
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса animals и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("ListAnimals", "gateway", listAnimals)
	m.Handle("CheckAnimal", "medical photos care meetings", checkAnimal)
	m.Handle("GetAnimal", "gateway medical", getAnimal)
	m.Handle("CreateAnimal", "member", saveAnimal)
	m.Handle("UpdateAnimal", "member", saveAnimal)
	m.Handle("ArchiveAnimal", "admin", archiveAnimal)
}
