package config

import (
	"flag"

	"github.com/caarlos0/env/v11"
)

type (
	Config struct {
		HTTP  server
		Agent agent
	}

	server struct {
		HTTPAddr string `env:"ADDRESS"`
	}

	agent struct {
		ServerAddr     string `env:"ADDRESS"`
		ReportInterval int    `env:"REPORT_INTERVAL"`
		PollInterval   int    `env:"POLL_INTERVAL"`
	}
)

func GetServerConfig() (*Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}

	flagAddr := flag.String("a", "localhost:8080", "адрес HTTP сервера")

	flag.Parse()

	if cfg.HTTP.HTTPAddr == "" {
		cfg.HTTP.HTTPAddr = *flagAddr
	}

	return &cfg, nil
}

func GetAgentConfig() (*Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}

	flagAddr := flag.String("a", "localhost:8080", "адрес HTTP эндпоинта сервера сбора метрик")
	flagReportInterval := flag.Int("r", 10, "частота отправки метрик на сервер")
	flagPollInterval := flag.Int("p", 2, "частота опроса метрик")

	flag.Parse()

	if cfg.Agent.ServerAddr == "" {
		cfg.Agent.ServerAddr = *flagAddr
	}

	if cfg.Agent.ReportInterval == 0 {
		cfg.Agent.ReportInterval = *flagReportInterval
	}

	if cfg.Agent.PollInterval == 0 {
		cfg.Agent.PollInterval = *flagPollInterval
	}

	return &cfg, nil
}
