// Package medical реализует gRPC-сервис medical.
package medical

import (
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса medical и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("HasMedicalBook", "animals", hasMedicalBook)
	m.Handle("PutProfile", "member", putProfile)
	m.Handle("GetMedicalBook", "member", book)
	m.Handle("ListMedicalRecords", "member", history)
	m.Handle("GetMedicalRecord", "member", record)
	m.Handle("CreateMedicalRecord", "member", saveRecord)
	m.Handle("UpdateMedicalRecord", "admin", saveRecord)
	m.Handle("DeleteMedicalRecord", "admin", deleteMedicalRecord)
}
