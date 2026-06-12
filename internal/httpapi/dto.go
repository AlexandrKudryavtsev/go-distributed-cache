package httpapi

import "time"

type errorRequest struct {
	Message string `json:"message"`
}

type cacheRequest struct {
	Value      string `json:"value"`
	TTLSeconds int    `json:"ttlSeconds"`
}

type cacheResponse struct {
	Key            string     `json:"key"`
	Value          string     `json:"value"`
	CreatedAt      time.Time  `json:"createdAt"`
	ExpiresAt      *time.Time `json:"expiresAt"`
	LastAccessedAt time.Time  `json:"lastAccessedAt"`
	AccessCount    int        `json:"accessCount"`
	SizeBytes      int64      `json:"sizeBytes"`
}
