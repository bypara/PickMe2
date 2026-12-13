//go:build integration

package sessions

import (
	"context"
	"testing"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	container "github.com/testcontainers/testcontainers-go/modules/redis"
	"google.golang.org/grpc/metadata"
)

func TestRedisState(t *testing.T) {
	ctx := t.Context()
	server, err := container.Run(ctx, "redis:7-alpine")
	require.NoError(t, err)
	defer server.Terminate(context.Background())
	address, err := server.Endpoint(ctx, "")
	require.NoError(t, err)
	cache := redis.NewClient(&redis.Options{Addr: address})
	defer cache.Close()
	require.NoError(t, cache.Ping(ctx).Err())

	t.Run("logout cannot be undone by redelivery", func(t *testing.T) {
		r := &service.Request{Context: metadata.NewIncomingContext(ctx, metadata.Pairs("flow", "browser")), App: &service.App{Secret: make([]byte, 32), Cache: cache}, ID: "1", Input: rpc.Data{"operation": "sample", "version": 1}}
		first, err := issue(r)
		require.NoError(t, err)
		second, err := issue(r)
		require.NoError(t, err)
		require.Equal(t, first, second)
		key := sessionKey(service.Text(first, "_session"))
		ttl, err := cache.TTL(ctx, key).Result()
		require.NoError(t, err)
		require.InDelta(t, 86400, ttl.Seconds(), 5)
		require.NoError(t, cache.Del(ctx, key).Err())
		_, err = issue(r)
		require.Error(t, err)
		require.Equal(t, int64(0), cache.Exists(ctx, key).Val())
	})
}
