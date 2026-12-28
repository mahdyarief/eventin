package repositories

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/permission"
)

func TestAccessCacheExpiresAndInvalidates(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	cache := newAccessCache(30*time.Second, func() time.Time { return now })
	uid, other := uuid.New(), uuid.New()

	if _, ok := cache.get(uid); ok {
		t.Fatal("empty cache must miss")
	}
	cache.put(uid, permission.Access{RoleKey: "editor"})
	cache.put(other, permission.Access{RoleKey: "member"})
	if a, ok := cache.get(uid); !ok || a.RoleKey != "editor" {
		t.Fatalf("hit = %+v %v", a, ok)
	}

	cache.invalidate(uid)
	if _, ok := cache.get(uid); ok {
		t.Fatal("invalidated entry must miss")
	}

	now = now.Add(30 * time.Second)
	if _, ok := cache.get(other); ok {
		t.Fatal("entry must expire after the TTL")
	}

	cache.put(uid, permission.Access{})
	cache.clear()
	if _, ok := cache.get(uid); ok {
		t.Fatal("clear must drop every entry")
	}
}

func TestAccessCacheSweepsExpiredEntriesWhenFull(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	cache := newAccessCache(time.Second, func() time.Time { return now })
	for range accessCacheSweepAt {
		cache.put(uuid.New(), permission.Access{})
	}
	now = now.Add(time.Second)
	cache.put(uuid.New(), permission.Access{})
	if len(cache.entries) != 1 {
		t.Fatalf("entries after sweep = %d, want 1", len(cache.entries))
	}
}
