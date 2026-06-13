package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/pkg/logger"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Logger  logger.Config `yaml:"logger"`
	Cache   CacheConfig   `yaml:"cache"`
	Cluster ClusterConfig `yaml:"cluster"`
}

type ServerConfig struct {
	Port            int      `yaml:"port"`
	ReadTimeout     Duration `yaml:"read_timeout"`
	WriteTimeout    Duration `yaml:"write_timeout"`
	ShutdownTimeout Duration `yaml:"shutdown_timeout"`
}

type CacheConfig struct {
	MaxKeys         int      `yaml:"max_keys"`
	MaxSizeBytes    int64    `yaml:"max_size_bytes"`
	CleanupInterval Duration `yaml:"cleanup_interval"`
}

type ClusterConfig struct {
	Self                string       `yaml:"self"`
	ReplicationFactor   int          `yaml:"replication_factor"`
	VirtualNodes        int          `yaml:"virtual_nodes"`
	HealthCheckInterval Duration     `yaml:"health_check_interval"`
	Nodes               []NodeConfig `yaml:"nodes"`
}

type NodeConfig struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed open config: %w", err)
	}
	defer file.Close()

	var cfg Config

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed unmarshal config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Normalize() {
	c.Cluster.Self = strings.TrimSpace(c.Cluster.Self)

	for i := 0; i < len(c.Cluster.Nodes); i++ {
		c.Cluster.Nodes[i].Name = strings.TrimSpace(c.Cluster.Nodes[i].Name)
		c.Cluster.Nodes[i].URL = strings.TrimSpace(c.Cluster.Nodes[i].URL)
	}

	c.Logger.Level = strings.TrimSpace(strings.ToLower(c.Logger.Level))
	if c.Logger.Level == "warning" {
		c.Logger.Level = "warn"
	}

	format := strings.TrimSpace(strings.ToLower(string(c.Logger.Format)))
	c.Logger.Format = logger.Format(format)
}
