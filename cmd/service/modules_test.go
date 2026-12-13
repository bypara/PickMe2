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
