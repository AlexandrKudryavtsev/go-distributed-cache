package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cache"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cluster"
)

type HTTPPeerClient struct {
	client *http.Client
}

func NewHTTPPeerClient() *HTTPPeerClient {
	return &HTTPPeerClient{
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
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

func toCacheItem(item cacheResponse) cache.Item {
	return cache.Item{
		Key:            item.Key,
		Value:          item.Value,
		CreatedAt:      item.CreatedAt,
		ExpiresAt:      item.ExpiresAt,
		LastAccessedAt: item.LastAccessedAt,
		AccessCount:    item.AccessCount,
		SizeBytes:      item.SizeBytes,
	}
}

func buildInternalCacheURL(node cluster.Node, key string) string {
	return node.URL + "/internal/cache/" + url.PathEscape(key)
}

func (p *HTTPPeerClient) Get(ctx context.Context, node cluster.Node, key string) (cache.Item, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		buildInternalCacheURL(node, key),
		nil,
	)
	if err != nil {
		return cache.Item{}, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return cache.Item{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return cache.Item{}, ErrCacheItemNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return cache.Item{}, fmt.Errorf("peer get %s: unexpected status %d", node.Name, resp.StatusCode)
	}

	var cacheItem cacheResponse

	err = json.NewDecoder(resp.Body).Decode(&cacheItem)
	if err != nil {
		return cache.Item{}, err
	}

	return toCacheItem(cacheItem), nil
}

func (p *HTTPPeerClient) Set(ctx context.Context, node cluster.Node, key, value string, ttl time.Duration) (cache.Item, error) {
	body, err := json.Marshal(
		map[string]any{
			"value":      value,
			"ttlSeconds": int(ttl.Seconds()),
		},
	)
	if err != nil {
		return cache.Item{}, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPut,
		buildInternalCacheURL(node, key),
		bytes.NewBuffer(body),
	)
	if err != nil {
		return cache.Item{}, err
	}
	req.Header.Add("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return cache.Item{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return cache.Item{}, fmt.Errorf("peer set %s: unexpected status %d", node.Name, resp.StatusCode)
	}

	var cacheItem cacheResponse

	err = json.NewDecoder(resp.Body).Decode(&cacheItem)
	if err != nil {
		return cache.Item{}, err
	}

	return toCacheItem(cacheItem), nil
}

func (p *HTTPPeerClient) Delete(ctx context.Context, node cluster.Node, key string) (bool, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodDelete,
		buildInternalCacheURL(node, key),
		nil,
	)
	if err != nil {
		return false, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if resp.StatusCode != http.StatusNoContent {
		return false, fmt.Errorf("peer delete %s: unexpected status %d", node.Name, resp.StatusCode)
	}

	return true, nil
}
