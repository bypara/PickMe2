//go:build integration

package backend

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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

	t.Run("only one confirmation succeeds", func(t *testing.T) {
		keys := []string{"verification:code:test:1", "verification:code:test:1:attempts"}
		require.NoError(t, cache.Set(ctx, keys[0], "digest", time.Minute).Err())
		var success atomic.Int32
		var wg sync.WaitGroup
		for range 12 {
			wg.Go(func() {
				n, err := cache.Eval(ctx, checkCode, keys, "digest").Int()
				if err != nil {
					t.Error(err)
				}
				if n == 1 {
					success.Add(1)
				}
			})
		}
		wg.Wait()
		require.Equal(t, int32(1), success.Load())
	})

	t.Run("five failures invalidate the code", func(t *testing.T) {
		keys := []string{"verification:code:test:2", "verification:code:test:2:attempts"}
		require.NoError(t, cache.Set(ctx, keys[0], "digest", time.Minute).Err())
		for range 5 {
			require.Equal(t, int64(0), cache.Eval(ctx, checkCode, keys, "wrong").Val())
		}
		require.Equal(t, int64(0), cache.Eval(ctx, checkCode, keys, "digest").Val())
		require.Equal(t, int64(0), cache.Exists(ctx, keys[0]).Val())
	})

	t.Run("logout cannot be undone by redelivery", func(t *testing.T) {
		r := &request{Context: metadata.NewIncomingContext(ctx, metadata.Pairs("flow", "browser")), app: &app{secret: make([]byte, 32), cache: cache}, id: "1", in: data{"operation": "sample", "version": 1}}
		first, err := issue(r)
		require.NoError(t, err)
		second, err := issue(r)
		require.NoError(t, err)
		require.Equal(t, first, second)
		key := sessionKey(text(first, "_session"))
		ttl, err := cache.TTL(ctx, key).Result()
		require.NoError(t, err)
		require.InDelta(t, 86400, ttl.Seconds(), 5)
		require.NoError(t, cache.Del(ctx, key).Err())
		_, err = issue(r)
		require.Error(t, err)
		require.Equal(t, int64(0), cache.Exists(ctx, key).Val())
	})
}
