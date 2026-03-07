package main

import (
	"log"
	"os"

	"github.com/hkmshb/git-proje/config"
	"github.com/hkmshb/git-proje/logging"
	"github.com/hkmshb/git-proje/server"
)

const (
	DefaultPort = "4000"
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

	port := os.Getenv("PORT")
	if port == "" {
		port = DefaultPort
	}

	svr := server.New(cfg, logger)
	return svr.Start(":" + port)
}
