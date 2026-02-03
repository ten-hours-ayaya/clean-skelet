package main

import (
	"log"

	"github.com/ten-hours-ayaya/clean-skelet/config"
	"github.com/ten-hours-ayaya/clean-skelet/internal/app"
)

func main() {
	// init configuration
	cfg, err := config.New()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	// Run app
	app.Run(cfg)
}
