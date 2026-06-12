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
