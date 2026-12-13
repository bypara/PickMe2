package balance

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdjustmentRequiresIdentityAndRevision(t *testing.T) {
	valid := adjustment{ShiftID: "1", UserID: "2", Revision: 1, Delta: -10}
	require.True(t, valid.valid())
	for _, a := range []adjustment{{UserID: "2", Revision: 1}, {ShiftID: "1", Revision: 1}, {ShiftID: "1", UserID: "2"}} {
		require.False(t, a.valid())
	}
}
