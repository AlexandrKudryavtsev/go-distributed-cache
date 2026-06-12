package cache

import "time"

type Item struct {
	Key            string
	Value          string
	CreatedAt      time.Time
	ExpiresAt      *time.Time
	LastAccessedAt time.Time
	AccessCount    int
	SizeBytes      int64
}

func (i Item) Expired(now time.Time) bool {
	return i.ExpiresAt != nil && !i.ExpiresAt.After(now)
}

func NewItem(key, value string, ttl time.Duration) Item {
	now := time.Now()

	item := Item{
		Key:            key,
		Value:          value,
		CreatedAt:      now,
		LastAccessedAt: now,
		AccessCount:    0,
		SizeBytes:      int64(len(key) + len(value)),
	}

	if ttl > 0 {
		expiresAt := now.Add(ttl)
		item.ExpiresAt = &expiresAt
	}

	return item
}
