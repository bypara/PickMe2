package main

import (
	"strings"
	"testing"

	pb "github.com/bypara/PickMe2/internal/gen/pickme/v1"
	"github.com/bypara/PickMe2/internal/platform"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/stretchr/testify/require"
)

// TestHandlersMatchProtobuf проверяет контракт каждого модуля отдельно.
func TestHandlersMatchProtobuf(t *testing.T) {
	defs := pb.File_pickme_v1_services_proto.Services()
	require.Len(t, platform.Services, defs.Len())
	require.Len(t, modules, defs.Len())
	for i := 0; i < defs.Len(); i++ {
		def := defs.Get(i)
		name := strings.ToLower(strings.TrimSuffix(string(def.Name()), "Service"))
		t.Run(name, func(t *testing.T) {
			require.Contains(t, platform.Services, name)
			require.Contains(t, modules, name)
			var m service.Module
			modules[name](&m)
			methods := m.Methods()
			require.Len(t, methods, def.Methods().Len())
			for j := 0; j < def.Methods().Len(); j++ {
				method := string(def.Methods().Get(j).Name())
				require.NotEmpty(t, methods[method], "нет метода или правил доступа для %s", method)
			}
		})
	}
}

// TestSensitiveRoutes ограничивает права на операции, меняющие чужие данные или состояние аккаунта.
func TestSensitiveRoutes(t *testing.T) {
	for _, tc := range []struct{ module, method, access string }{
		{"users", "ChangePassword", "verification"},
		{"users", "DeactivateUser", "admin"},
		{"sessions", "CreateVerifiedSession", "verification"},
		{"animals", "ArchiveAnimal", "admin"},
		{"medical", "CreateMedicalRecord", "member"},
		{"medical", "UpdateMedicalRecord", "admin"},
		{"medical", "DeleteMedicalRecord", "admin"},
		{"shifts", "CreateShift", "admin"},
		{"shifts", "CheckIn", "member"},
		{"balance", "RecordShiftResult", "shifts"},
		{"email", "RetryEmail", "admin"},
	} {
		t.Run(tc.module+"/"+tc.method, func(t *testing.T) {
			var m service.Module
			modules[tc.module](&m)
			require.Equal(t, tc.access, m.Methods()[tc.method])
		})
	}
}
