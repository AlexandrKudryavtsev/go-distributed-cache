package httpapi

import "github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cache"

func toCacheItemResponse(item cache.Item) cacheResponse {
	return cacheResponse{
		Key:            item.Key,
		Value:          item.Value,
		CreatedAt:      item.CreatedAt,
		ExpiresAt:      item.ExpiresAt,
		LastAccessedAt: item.LastAccessedAt,
		AccessCount:    item.AccessCount,
		SizeBytes:      item.SizeBytes,
	}
}
