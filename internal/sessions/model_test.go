package sessions

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExistingSessionFormat(t *testing.T) {
	raw := []byte(`{"id":"42","version":2,"issued_by_operation_id":"abc","expires_at":"2026-01-02T00:00:00Z"}`)
	var s sessionState
	require.NoError(t, json.Unmarshal(raw, &s))
	require.Equal(t, "42", s.ID)
	require.Equal(t, int64(2), s.Version)
	encoded, err := json.Marshal(s)
	require.NoError(t, err)
	require.JSONEq(t, string(raw), string(encoded))
}
