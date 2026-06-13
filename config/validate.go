package config

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/pkg/logger"
)

func isValidURL(row string) bool {
	u, err := url.Parse(row)
	if err != nil {
		return false
	}

	return u.Scheme != "" && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}

func (c *Config) Validate() error {
	// server
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return errors.New("invalid server port")
	}
	if c.Server.ReadTimeout.Duration <= 0 {
		return errors.New("invalid read timeout")
	}
	if c.Server.WriteTimeout.Duration <= 0 {
		return errors.New("invalid write timeout")
	}
	if c.Server.ShutdownTimeout.Duration <= 0 {
		return errors.New("invalid shutdown timeout")
	}

	// logger
	switch c.Logger.Format {
	case logger.JSONFormat, logger.TextFormat:
	default:
		return errors.New("invalid logger format")
	}

	switch c.Logger.Level {
	case "debug", "info", "warn", "error":
	default:
		return errors.New("invalid logger level")
	}

	// cache
	if c.Cache.MaxKeys <= 0 {
		return errors.New("invalid max keys")
	}
	if c.Cache.MaxKeys > 10_000_000 {
		return errors.New("max keys too much")
	}

	if c.Cache.MaxSizeBytes <= 0 {
		return errors.New("invalid max size bytes")
	}
	if c.Cache.MaxSizeBytes > 1024*1024*1024*1024 {
		return errors.New("max size bytes too much")
	}

	if c.Cache.CleanupInterval.Duration <= 0 {
		return errors.New("invalid cleanup interval")
	}

	// cluster
	if len(c.Cluster.Nodes) == 0 {
		return errors.New("empty cluster nodes")
	}
	seenNodes := make(map[string]struct{}, len(c.Cluster.Nodes))
	seenURL := make(map[string]struct{}, len(c.Cluster.Nodes))
	for i, node := range c.Cluster.Nodes {
		if node.Name == "" {
			return fmt.Errorf("node %d: invalid name", i)
		}
		if _, ok := seenNodes[node.Name]; ok {
			return fmt.Errorf("node %d: duplicate name", i)
		}
		if !isValidURL(node.URL) {
			return fmt.Errorf("node %d: invalid url", i)
		}
		if _, ok := seenURL[node.URL]; ok {
			return fmt.Errorf("node %d: duplicate url", i)
		}
		seenNodes[node.Name] = struct{}{}
		seenURL[node.URL] = struct{}{}
	}

	if c.Cluster.Self == "" {
		return errors.New("invalid cluster self")
	}
	if _, ok := seenNodes[c.Cluster.Self]; !ok {
		return errors.New("self node not in nodes")
	}

	if c.Cluster.ReplicationFactor < 0 || c.Cluster.ReplicationFactor > len(c.Cluster.Nodes)-1 {
		return errors.New("invalid replication factor")
	}
	if c.Cluster.VirtualNodes <= 0 || c.Cluster.VirtualNodes > 10_000 {
		return errors.New("invalid virtual nodes")
	}
	if c.Cluster.HealthCheckInterval.Duration <= 0 {
		return errors.New("invalid health check interval")
	}

	return nil
}
