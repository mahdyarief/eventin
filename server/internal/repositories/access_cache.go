package repositories

import (
	"sync"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/permission"
)

// accessCacheSweepAt is the size above which put drops expired entries, so
// users who stop calling do not stay in memory forever.
const accessCacheSweepAt = 4096

// accessCache keeps users' access in process for a short TTL.
// shortcut: invalidation is local to one instance, other replicas see a
// change only after the TTL; move to Redis pub/sub when >1 replica needs it
// instantly.
type accessCache struct {
	mu      sync.Mutex
	ttl     time.Duration
	now     func() time.Time
	entries map[uuid.UUID]accessCacheEntry
}

type accessCacheEntry struct {
	access  permission.Access
	expires time.Time
}

func newAccessCache(ttl time.Duration, now func() time.Time) *accessCache {
	return &accessCache{ttl: ttl, now: now, entries: map[uuid.UUID]accessCacheEntry{}}
}

func (c *accessCache) get(uid uuid.UUID) (permission.Access, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[uid]
	if !ok || !c.now().Before(e.expires) {
		return permission.Access{}, false
	}
	return e.access, true
}

func (c *accessCache) put(uid uuid.UUID, a permission.Access) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	if len(c.entries) >= accessCacheSweepAt {
		c.sweep(now)
	}
	c.entries[uid] = accessCacheEntry{access: a, expires: now.Add(c.ttl)}
}

// sweep drops expired entries; the caller holds mu.
func (c *accessCache) sweep(now time.Time) {
	for uid, e := range c.entries {
		if !now.Before(e.expires) {
			delete(c.entries, uid)
		}
	}
}

func (c *accessCache) invalidate(uid uuid.UUID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, uid)
}

func (c *accessCache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.entries)
}
