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

func New(cache *cache.Cache, router *cluster.Router, peerClient PeerClient, selfNode string) *CacheService {
	return &CacheService{
		localCache: cache,
		router:     router,
		selfNode:   selfNode,
		peerClient: peerClient,
	}
}

func (s *CacheService) ownersFor(key string) ([]cluster.Node, error) {
	node, ok := s.router.Owners(key)
	if !ok {
		return []cluster.Node{}, ErrRouteNotFound
	}

	return node, nil
}

func (s *CacheService) Set(ctx context.Context, key, value string, ttl time.Duration) (cache.Item, error) {
	nodes, err := s.ownersFor(key)
	if err != nil {
		return cache.Item{}, err
	}

	var res cache.Item
	saved := false

	for _, node := range nodes {
		var item cache.Item

		if node.Name == s.selfNode {
			item, err = s.SetLocal(ctx, key, value, ttl)
		} else {
			item, err = s.peerClient.Set(ctx, node, key, value, ttl)
		}

		if err != nil {
			return cache.Item{}, err
		}

		if !saved {
			res = item
			saved = true
		}
	}

	return res, nil
}

func (s *CacheService) SetLocal(ctx context.Context, key, value string, ttl time.Duration) (cache.Item, error) {
	item, stored := s.localCache.Set(key, value, ttl)

	if !stored {
		return cache.Item{}, ErrCacheItemNotStored
	}

	return item, nil
}

func (s *CacheService) Get(ctx context.Context, key string) (cache.Item, error) {
	nodes, err := s.ownersFor(key)
	if err != nil {
		return cache.Item{}, err
	}

	for _, node := range nodes {
		var item cache.Item

		if node.Name == s.selfNode {
			item, err = s.GetLocal(ctx, key)
		} else {
			item, err = s.peerClient.Get(ctx, node, key)
		}

		if err == nil {
			return item, nil
		}
	}

	return cache.Item{}, ErrCacheItemNotFound
}

func (s *CacheService) GetLocal(ctx context.Context, key string) (cache.Item, error) {
	item, ok := s.localCache.Get(key)
	if !ok {
		return cache.Item{}, ErrCacheItemNotFound
	}

	return item, nil
}

func (s *CacheService) Delete(ctx context.Context, key string) (bool, error) {
	nodes, err := s.ownersFor(key)
	if err != nil {
		return false, err
	}

	deleted := false

	for _, node := range nodes {
		ok := false
		if node.Name == s.selfNode {
			ok, err = s.DeleteLocal(ctx, key)
		} else {
			ok, err = s.peerClient.Delete(ctx, node, key)
		}

		if err != nil {
			return false, err
		}

		if ok {
			deleted = true
		}
	}

	return deleted, nil
}

func (s *CacheService) DeleteLocal(ctx context.Context, key string) (bool, error) {
	ok := s.localCache.Delete(key)

	return ok, nil
}

func (s *CacheService) Stats(ctx context.Context) cache.Stats {
	return s.localCache.Stats()
}
