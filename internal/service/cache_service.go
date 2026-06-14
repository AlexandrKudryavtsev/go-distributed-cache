package service

import (
	"context"
	"time"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cache"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cluster"
)

type CacheService struct {
	localCache *cache.Cache
	router     *cluster.Router
	selfNode   string
}

func New(cache *cache.Cache, router *cluster.Router, selfNode string) *CacheService {
	return &CacheService{
		localCache: cache,
		router:     router,
		selfNode:   selfNode,
	}
}

func (s *CacheService) ensureLocalOwner(key string) error {
	node, ok := s.router.Owner(key)
	if !ok {
		return ErrOwnerNotFound
	}
	if node.Name != s.selfNode {
		return KeyOwnedByAnotherNodeError{Owner: node}
	}
	return nil
}

func (s *CacheService) Set(ctx context.Context, key, value string, ttl time.Duration) (cache.Item, error) {
	err := s.ensureLocalOwner(key)
	if err != nil {
		return cache.Item{}, err
	}

	return s.SetLocal(ctx, key, value, ttl)
}

func (s *CacheService) SetLocal(ctx context.Context, key, value string, ttl time.Duration) (cache.Item, error) {
	item, stored := s.localCache.Set(key, value, ttl)

	if !stored {
		return cache.Item{}, ErrCacheItemNotStored
	}

	return item, nil
}

func (s *CacheService) Get(ctx context.Context, key string) (cache.Item, error) {
	err := s.ensureLocalOwner(key)
	if err != nil {
		return cache.Item{}, err
	}

	return s.GetLocal(ctx, key)
}

func (s *CacheService) GetLocal(ctx context.Context, key string) (cache.Item, error) {
	item, ok := s.localCache.Get(key)
	if !ok {
		return cache.Item{}, ErrCacheItemNotFound
	}

	return item, nil
}

func (s *CacheService) Delete(ctx context.Context, key string) (bool, error) {
	err := s.ensureLocalOwner(key)
	if err != nil {
		return false, err
	}

	return s.DeleteLocal(ctx, key)
}

func (s *CacheService) DeleteLocal(ctx context.Context, key string) (bool, error) {
	ok := s.localCache.Delete(key)

	return ok, nil
}

func (s *CacheService) Stats(ctx context.Context) cache.Stats {
	return s.localCache.Stats()
}
