# go-cache

Namespaced string caching for Go with in-memory and Redis backends. Both backends
support expiring keys, counters, atomic set-if-absent and atomic get-and-delete.
Use Redis when multiple processes need to share cache state. Redis 6.2 or later
is required for atomic get-and-delete.

```sh
go get github.com/ahaodev/go-cache
```

```go
import "github.com/ahaodev/go-cache"

c := cache.NewMemoryCache(cache.MemoryConfig{})
defer c.Close(ctx)
created, err := c.SetIfAbsent(ctx, "jobs", "job-id", "pending", time.Minute)
```

Run `go test -race ./...` for the memory tests. Set `SHADMIN_TEST_REDIS` to a
Redis address to exercise the same atomic operations against Redis.
