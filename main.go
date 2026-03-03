package main

import (
	"log"

	"github.com/hkmshb/git-proje/config"
	"github.com/hkmshb/git-proje/logging"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger, err := logging.NewLogger(cfg.LogLevel)
	if err != nil {
		return err
	}

	logger.Info("config", "value", cfg)
	return nil
}
