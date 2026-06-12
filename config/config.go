package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/pkg/logger"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig  `yaml:"server"`
	Logger logger.Config `yaml:"logger"`
	Cache  CacheConfig   `yaml:"cache"`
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

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed read config: %w", err)
	}

	var cfg Config

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed unmarshal config: %w", err)
	}

	return &cfg, nil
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
	format := strings.TrimSpace(strings.ToLower(string(c.Logger.Format)))
	level := strings.TrimSpace(strings.ToLower(c.Logger.Level))

	switch format {
	case logger.JSONFormat, logger.TextFormat:
	default:
		return errors.New("invalid logger format")
	}

	switch level {
	case "debug", "info", "warn", "warning", "error":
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

	return nil
}
