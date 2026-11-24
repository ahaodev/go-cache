package cache

import (
	"context"
	"crypto/rand"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAtomicOperations(t *testing.T) {
	t.Run("memory", func(t *testing.T) {
		testAtomicOperations(t, NewMemoryCache(MemoryConfig{}))
	})
	t.Run("redis", func(t *testing.T) {
		addr := os.Getenv("SHADMIN_TEST_REDIS")
		if addr == "" {
			t.Skip("set SHADMIN_TEST_REDIS to run Redis integration tests")
		}
		c, err := NewForRuntime(RuntimeConfig{UseRedis: true, Redis: RedisConfig{Addr: addr}})
		if err != nil {
			t.Fatal(err)
		}
		testAtomicOperations(t, c)
	})
}

func testAtomicOperations(t *testing.T, c Cacher) {
	t.Helper()
	ctx := context.Background()
	ns := "shared-cache-test-" + rand.Text()
	t.Cleanup(func() {
		_ = c.Delete(ctx, ns, "key")
		if err := c.Close(ctx); err != nil {
			t.Error(err)
		}
	})

	for _, operation := range []struct {
		name string
		run  func() (bool, error)
	}{
		{"SetIfAbsent", func() (bool, error) {
			return c.SetIfAbsent(ctx, ns, "key", "value", time.Minute)
		}},
		{"GetAndDelete", func() (bool, error) {
			_, ok, err := c.GetAndDelete(ctx, ns, "key")
			return ok, err
		}},
	} {
		t.Run(operation.name, func(t *testing.T) {
			var wg sync.WaitGroup
			var successes atomic.Int64
			for range 16 {
				wg.Go(func() {
					ok, err := operation.run()
					if err != nil {
						t.Error(err)
					}
					if ok {
						successes.Add(1)
					}
				})
			}
			wg.Wait()
			if got := successes.Load(); got != 1 {
				t.Errorf("successful operations = %d, want 1", got)
			}
		})
	}
}
