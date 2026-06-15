package app

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/config"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cache"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cluster"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/httpapi"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/service"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/pkg/httpserver"
	"github.com/AlexandrKudryavtsev/go-distributed-cache/pkg/logger"
)

func Start(cfg *config.Config) error {
	log := logger.New(cfg.Logger)

	appCache := cache.New(cache.CacheConfig{
		MaxKeys:         cfg.Cache.MaxKeys,
		MaxSizeBytes:    cfg.Cache.MaxSizeBytes,
		CleanupInterval: cfg.Cache.CleanupInterval.Duration,
	})

	cleanupContext, cancelCleanupContext := context.WithCancel(context.Background())
	defer cancelCleanupContext()

	go appCache.RunCleaner(cleanupContext)

	nodes := make([]cluster.Node, len(cfg.Cluster.Nodes))
	for i, n := range cfg.Cluster.Nodes {
		nodes[i] = cluster.Node(n)
	}

	appHealthChecker := cluster.NewHealthChecker(nodes, cfg.Cluster.Self, cfg.Cluster.HealthCheckInterval.Duration)

	healthCheckerContext, cancelHealthChecker := context.WithCancel(context.Background())
	defer cancelHealthChecker()
	go appHealthChecker.Start(healthCheckerContext)

	peerClient := service.NewHTTPPeerClient()
	appRing := cluster.NewRouter(appHealthChecker, cfg.Cluster.VirtualNodes, cfg.Cluster.ReplicationFactor)
	appService := service.New(appCache, appRing, peerClient, cfg.Cluster.Self)

	mux := http.NewServeMux()

	api := httpapi.New(appService)

	api.Register(mux)

	httpServer := httpserver.New(
		mux,
		httpserver.Port(cfg.Server.Port),
		httpserver.ReadTimeout(cfg.Server.ReadTimeout.Duration),
		httpserver.WriteTimeout(cfg.Server.WriteTimeout.Duration),
		httpserver.ShutdownTimeout(cfg.Server.ShutdownTimeout.Duration),
	)

	httpServer.Start()
	log.Info("starting http server", "port", cfg.Server.Port)

	notify := httpServer.Notify()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(quit)

	select {
	case err, ok := <-notify:
		if ok && err != nil {
			log.Error("http server", "error", err)
			return err
		}
		log.Info("http server stopped")

	case sig := <-quit:
		log.Info("signal received", "signal", sig)

		if err := httpServer.Shutdown(); err != nil {
			log.Error("http server shutdown", "error", err)
			return err
		}
		log.Info("http server stopped")
	}

	return nil
}
