package cache

type Stats struct {
	Keys      int
	SizeBytes int64
	Hits      int64
	Misses    int64
	Evictions int64
	Expired   int64
}

func (c *Cache) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()

	stats := c.stats
	stats.Keys = len(c.items)
	stats.SizeBytes = c.currentSizeBytes

	return stats
}
