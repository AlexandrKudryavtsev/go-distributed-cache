package cluster

import (
	"context"
	"net/http"
	"sync"
	"time"
)

type HealthChecker struct {
	nodes    []Node
	selfNode string
	alive    map[string]bool
	mu       sync.RWMutex
	client   *http.Client
	interval time.Duration
}

func NewHealthChecker(nodes []Node, selfNode string, interval time.Duration) *HealthChecker {
	alive := make(map[string]bool, len(nodes))

	for _, node := range nodes {
		if node.Name == selfNode {
			alive[selfNode] = true
		} else {
			alive[node.Name] = false
		}
	}

	return &HealthChecker{
		nodes:    nodes,
		selfNode: selfNode,
		alive:    alive,
		mu:       sync.RWMutex{},
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
		interval: interval,
	}
}

func (h *HealthChecker) Start(ctx context.Context) {
	h.check()

	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			h.check()
		case <-ctx.Done():
			return
		}
	}
}

func (h *HealthChecker) check() {
	for _, node := range h.nodes {
		if node.Name == h.selfNode {
			continue
		}

		resp, err := h.client.Get(node.URL + "/health")

		alive := false
		if err == nil {
			resp.Body.Close()
			alive = resp.StatusCode >= 200 && resp.StatusCode < 300
		}

		h.mu.Lock()
		h.alive[node.Name] = alive
		h.mu.Unlock()
	}
}

func (h *HealthChecker) AliveNodes() []Node {
	h.mu.RLock()
	defer h.mu.RUnlock()

	res := make([]Node, 0, len(h.nodes))
	for _, node := range h.nodes {
		if h.alive[node.Name] {
			res = append(res, node)
		}
	}

	return res
}
