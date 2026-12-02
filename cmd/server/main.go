package main

import (
	"log"

	"github.com/Projectoutlast/ypracticum-metrics/internal/app"
	"github.com/Projectoutlast/ypracticum-metrics/internal/config"
)

func main() {
	cfg, err := config.GetServerConfig()
	if err != nil {
		log.Fatal(err)
	}

	app.RunServer(cfg)
}
