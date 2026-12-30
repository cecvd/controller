package main

import (
	"log/slog"
	"os"
	"strings"

	"github.com/fingernailz/controller/internal/logging"
	"github.com/fingernailz/controller/internal/store"
)

const serviceName = "controller"

func main() {
	rawLevel := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL")))
	if rawLevel == "" {
		rawLevel = "info"
	}

	level, err := logging.ParseLevel(rawLevel)
	if err != nil {
		fallback := logging.New(os.Stdout, slog.LevelInfo)
		fallback.Error("startup failed", "service", serviceName, "error", err.Error())
		os.Exit(1)
	}

	logger := logging.New(os.Stdout, level)
	slog.SetDefault(logger)

	edges, err := store.ParseEdges(os.Getenv("EDGES"))
	if err != nil {
		logger.Error("startup failed", "service", serviceName, "error", err.Error())
		os.Exit(1)
	}

	edgeStore := store.New(edges)
	logger.Info("controller configured",
		"service", serviceName,
		"log_level", rawLevel,
		"edges", edgeStore.EdgeURLs(),
	)
}
