package main

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

// config holds the settings read from environment variables.
type config struct {
	// Addr defaults to localhost only, because there is no auth yet.
	Addr        string `env:"ADDR" envDefault:"127.0.0.1:8080"`
	DatabaseURL string `env:"DATABASE_URL,required,notEmpty"`
}

// loadConfig reads the configuration and reports all invalid variables at once.
func loadConfig() (config, error) {
	cfg, err := env.ParseAs[config]()
	if err != nil {
		return config{}, fmt.Errorf("load config: %w", err)
	}

	return cfg, nil
}
