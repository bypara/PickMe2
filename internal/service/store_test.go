package service

import (
	"testing"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/stretchr/testify/require"
)

// TestStorePagination проверяет границы страницы без обращения к БД.
func TestStorePagination(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int
	}{{"", 25}, {" 1 ", 1}, {"100", 100}, {"0", 0}, {"101", 0}, {"bad", 0}} {
		r := &Request{Context: t.Context(), App: &App{}, Input: rpc.Data{"limit": tc.raw}}
		got, err := r.Store().Limit()
		require.Equal(t, tc.want, got)
		if tc.want == 0 {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
		}
	}
	for _, cursor := range []string{"-1", "0", "broken"} {
		r := &Request{Context: t.Context(), App: &App{}, Input: rpc.Data{"cursor": cursor}}
		_, err := r.Store().List("SELECT id FROM example WHERE TRUE")
		require.Error(t, err)
		require.Equal(t, 422, rpc.Public(err).Status)
	}
	items := []rpc.Data{{"id": "3"}, {"id": "2"}, {"id": "1"}}
	require.Equal(t, rpc.Data{"items": items[:2], "next_cursor": "2"}, Page(items, 2))
	require.Equal(t, rpc.Data{"items": []rpc.Data{}, "next_cursor": nil}, Page(nil, 2))
}
