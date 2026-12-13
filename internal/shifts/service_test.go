package shifts

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPlannedInterval(t *testing.T) {
	start := time.Now().UTC().Truncate(time.Second).Add(time.Hour)
	ts := func(d time.Duration) string { return start.Add(d).Format(time.RFC3339) }
	_, _, err := planned(ts(0), ts(time.Minute))
	require.NoError(t, err)
	for _, tc := range [][2]string{{ts(0), ts(59 * time.Second)}, {ts(-2 * time.Hour), ts(0)}, {"invalid", ts(0)}} {
		_, _, err := planned(tc[0], tc[1])
		require.Error(t, err)
	}
}
