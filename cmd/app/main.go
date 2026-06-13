package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/config"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/app"
)

func main() {
	configPath := flag.String("config", "./config/config.yaml", "path to config")
	port := flag.Int("port", 0, "http server port override")
	self := flag.String("self", "", "cluster self node override")

	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed load config: %v", err)
		os.Exit(1)
	}

	if *port != 0 {
		cfg.Server.Port = *port
	}
	if *self != "" {
		cfg.Cluster.Self = *self
	}

	cfg.Normalize()
	if err = cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "invalid config: %v", err)
		os.Exit(1)
	}

	if err = app.Start(cfg); err != nil {
		os.Exit(1)
	}
}
