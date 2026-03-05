package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/hkmshb/git-proje/logging"
)

// Config holds application configuration
type Config struct {
	BaseDir  string
	LogLevel logging.Level
}

// Load reads configuration from CLI flags and environment variables
func Load() (*Config, error) {
	cfg := defaultConfig()

	if err := loadFromEnv(cfg); err != nil {
		return nil, err
	}

	if err := loadFromFlag(cfg); err != nil {
		return nil, err
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (cfg *Config) validate() error {
	if cfg.BaseDir == "" {
		return fmt.Errorf("BaseDir required. Set with --base-dir flag or GIT_PROJE_BASE_DIR env var")
	}

	info, err := os.Stat(cfg.BaseDir)
	if os.IsNotExist(err) {
		return fmt.Errorf("BaseDir path does not exists: %s", cfg.BaseDir)
	}
	if err != nil {
		return fmt.Errorf("error accessing BaseDir: %v", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("BaseDir must be a directory, not a file: %s", cfg.BaseDir)
	}

	if cfg.LogLevel == "" {
		cfg.LogLevel = logging.LevelWarn
	}

	return nil
}

func defaultConfig() *Config {
	return &Config{
		LogLevel: "warn",
	}
}

func loadFromEnv(cfg *Config) (err error) {
	baseDir := os.Getenv("GIT_PROJE_BASE_DIR")
	if baseDir != "" {
		cfg.BaseDir = baseDir
	}

	logLevel := os.Getenv("GIT_PROJE_LOG_LEVEL")
	if logLevel != "" {
		if cfg.LogLevel, err = logging.Parse(logLevel); err != nil {
			return err
		}
	}

	return nil
}

func loadFromFlag(cfg *Config) (err error) {
	baseDir := flag.String("base-dir", "", "Base directory containing git repositories")
	logLevel := flag.String("log-level", "", "Log level (debug, info, warn, error)")
	verbose := flag.Bool("v", false, "Verbose output (sets log level to debug)")

	flag.Parse()

	if *baseDir != "" {
		cfg.BaseDir = *baseDir
	}

	if *logLevel != "" {
		if cfg.LogLevel, err = logging.Parse(*logLevel); err != nil {
			return err
		}
	}

	if *verbose == true {
		cfg.LogLevel = logging.LevelDebug
	}

	return nil
}
