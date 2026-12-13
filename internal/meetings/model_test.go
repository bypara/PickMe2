package meetings

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReviewTransitions(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		allowed  bool
	}{
		{"pending", "approved", true}, {"pending", "rejected", true}, {"pending", "completed", false},
		{"approved", "approved", true}, {"approved", "completed", true}, {"completed", "approved", false},
		{"cancelled", "approved", false}, {"rejected", "completed", false},
	} {
		require.Equal(t, tc.allowed, canReview(tc.from, tc.to), "%s -> %s", tc.from, tc.to)
	}
}
