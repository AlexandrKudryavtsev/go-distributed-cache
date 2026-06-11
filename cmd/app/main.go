package main

import (
	"fmt"
	"os"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/config"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/app"
)

func main() {
	cfg, err := config.Load("./config/config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed load config: %v", err)
		os.Exit(1)
	}

	if err = cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "invalid config: %v", err)
		os.Exit(1)
	}

	if err = app.Start(cfg); err != nil {
		os.Exit(1)
	}
}
