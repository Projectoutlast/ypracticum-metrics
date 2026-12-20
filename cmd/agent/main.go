package main

import (
	"log"

	"github.com/Projectoutlast/ypracticum-metrics/internal/app/agent"
	"github.com/Projectoutlast/ypracticum-metrics/internal/config"
)

func main() {
	cfg, err := config.GetAgentConfig()
	if err != nil {
		log.Fatal(err)
	}

	if err := agent.RunAgent(cfg); err != nil {
		log.Fatal(err)
	}
}
