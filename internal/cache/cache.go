package cache

import (
	"container/list"
	"sync"
	"time"
)

type CacheConfig struct {
	MaxKeys         int
	MaxSizeBytes    int64
	CleanupInterval time.Duration
}

type Cache struct {
	mu               sync.Mutex
	currentSizeBytes int64
	cfg              CacheConfig
	stats            Stats

	items   map[string]*list.Element
	lruList *list.List
}

func New(cfg CacheConfig) *Cache {
	return &Cache{
		mu:               sync.Mutex{},
		currentSizeBytes: 0,
		cfg:              cfg,

		items:   make(map[string]*list.Element),
		lruList: list.New(),
	}
}

func (c *Cache) Set(key, value string, ttl time.Duration) (Item, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		c.removeElement(el)
	}

	newItem := NewItem(key, value, ttl)

	el := c.lruList.PushFront(&newItem)
	c.items[key] = el
	c.currentSizeBytes += newItem.SizeBytes

	for c.needsEviction() {
		lastUsed := c.lruList.Back()

		if lastUsed == nil {
			break
		}

		c.removeElement(lastUsed)
		c.stats.Evictions++
	}

	_, stored := c.items[key]
	return newItem, stored
}

func (c *Cache) Get(key string) (Item, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()

	el, ok := c.items[key]
	if !ok {
		c.stats.Misses++
		return Item{}, false
	}

	item := el.Value.(*Item)

	if item.Expired(now) {
		c.removeElement(el)
		c.stats.Misses++
		c.stats.Expired++

		return Item{}, false
	}

	item.AccessCount++
	item.LastAccessedAt = now
	c.stats.Hits++

	c.lruList.MoveToFront(el)

	return *item, true
}

func (c *Cache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	el, ok := c.items[key]
	if !ok {
		return false
	}

	c.removeElement(el)

	return true
}

func (c *Cache) removeElement(el *list.Element) {
	item := el.Value.(*Item)
	delete(c.items, item.Key)

	c.currentSizeBytes -= item.SizeBytes
	c.lruList.Remove(el)
}

func (c *Cache) needsEviction() bool {
	return c.currentSizeBytes > c.cfg.MaxSizeBytes || len(c.items) > c.cfg.MaxKeys
}
