package service

import (
	"context"
	"time"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cache"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cluster"
)

type PeerClient interface {
	Set(context.Context, cluster.Node, string, string, time.Duration) (cache.Item, error)
	Get(context.Context, cluster.Node, string) (cache.Item, error)
	Delete(context.Context, cluster.Node, string) (bool, error)
}

type CacheService struct {
	localCache *cache.Cache
	router     *cluster.Router
	selfNode   string
	peerClient PeerClient
}

func New(cache *cache.Cache, router *cluster.Router, selfNode string, peerClient PeerClient) *CacheService {
	return &CacheService{
		localCache: cache,
		router:     router,
		selfNode:   selfNode,
		peerClient: peerClient,
	}
}

func (s *CacheService) ownerFor(key string) (cluster.Node, error) {
	node, ok := s.router.Owner(key)
	if !ok {
		return cluster.Node{}, ErrOwnerNotFound
	}

	return node, nil
}

func (s *CacheService) Set(ctx context.Context, key, value string, ttl time.Duration) (cache.Item, error) {
	node, err := s.ownerFor(key)
	if err != nil {
		return cache.Item{}, err
	}

	if node.Name != s.selfNode {
		return s.peerClient.Set(ctx, node, key, value, ttl)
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
	node, err := s.ownerFor(key)
	if err != nil {
		return cache.Item{}, err
	}

	if node.Name != s.selfNode {
		return s.peerClient.Get(ctx, node, key)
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
	node, err := s.ownerFor(key)
	if err != nil {
		return false, err
	}

	if node.Name != s.selfNode {
		return s.peerClient.Delete(ctx, node, key)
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
