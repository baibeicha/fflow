package main

import (
	"log"
	"os"

	"github.com/baibeicha/fflow/internal/fflow/cli"
	"github.com/baibeicha/fflow/pkg/logger"
)

func main() {
	appLogger, err := logger.New(
		logger.WithEnv("dev"),
		logger.WithLevel("err"),
	)
	if err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer func(appLogger *logger.Logger) {
		err := appLogger.Close()
		if err != nil {
			appLogger.Error("failed to close logger", "err", err)
		}
	}(appLogger)

	if err := cli.Execute(); err != nil {
		appLogger.Error("failed to execute command", "err", err)
		os.Exit(1)
	}
}
