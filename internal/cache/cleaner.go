package cache

import (
	"context"
	"time"
)

func (c *Cache) RunCleaner(ctx context.Context) {
	ticker := time.NewTicker(c.cfg.CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.CleanupExpired()
		case <-ctx.Done():
			return
		}
	}
}

func (c *Cache) CleanupExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	removed := 0

	for e := c.lruList.Front(); e != nil; {
		next := e.Next()

		item := e.Value.(*Item)

		if item.Expired(now) {
			c.stats.Expired++
			c.removeElement(e)
			removed++
		}

		e = next
	}

	return removed
}
