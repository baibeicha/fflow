package main

import (
	"log"
	"os"

	"github.com/baibeicha/fflow/internal/fflow/cli"
	"github.com/baibeicha/fflow/pkg/logger"
)

func main() {
	os.Exit(run())
}

func run() int {
	appLogger, err := logger.New(
		logger.WithEnv("dev"),
		logger.WithLevel("err"),
	)
	if err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer func() {
		if err := appLogger.Close(); err != nil {
			appLogger.Error("failed to close logger", "err", err)
		}
	}()

	if err := cli.Execute(); err != nil {
		return 1
	}
	return 0
}
