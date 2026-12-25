package config

import (
	"flag"
	"os"

	"github.com/caarlos0/env/v11"
)

type (
	Config struct {
		App      app
		HTTP     server
		Agent    agent
		Dadabase db
	}

	app struct {
		LogLevel string `env:"LOG_LEVEL"`
	}

	server struct {
		HTTPAddr        string `env:"ADDRESS"`
		StoreInterval   int    `env:"STORE_INTERVAL"`
		FileStoragePath string `env:"FILE_STORAGE_PATH"`
		Restore         bool   `env:"RESTORE"`
	}

	agent struct {
		ServerAddr     string `env:"ADDRESS"`
		ReportInterval int    `env:"REPORT_INTERVAL"`
		PollInterval   int    `env:"POLL_INTERVAL"`
		ID             string `env:"AGENT_ID"`
	}

	db struct {
		DSN string `env:"DATABASE_DSN"`
	}
)

func GetServerConfig() (*Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}

	flagLogLevel := flag.String("l", "debug", "уровень логирования")
	flagAddr := flag.String("a", "localhost:8080", "адрес HTTP сервера")
	flagStoreInterval := flag.Int("i", 300, "Интервал в секундах, по истечении которого текущие показания сервера сохраняются на диск")
	flagFileStoragePath := flag.String("f", "", "Путь до файла, куда сохраняются текущие значения метрик")
	flagRestore := flag.Bool("r", false, "значение определяющее, следует ли загружать значения из указанного файла при старте сервера.")
	flagDBDSN := flag.String("d", "", "строка адреса подключения к БД")

	flag.Parse()

	if _, ok := os.LookupEnv("LOG_LEVEL"); !ok {
		cfg.App.LogLevel = *flagLogLevel
	}

	if _, ok := os.LookupEnv("ADDRESS"); !ok {
		cfg.HTTP.HTTPAddr = *flagAddr
	}

	if _, ok := os.LookupEnv("STORE_INTERVAL"); !ok {
		cfg.HTTP.StoreInterval = *flagStoreInterval
	}

	if _, ok := os.LookupEnv("FILE_STORAGE_PATH"); !ok {
		cfg.HTTP.FileStoragePath = *flagFileStoragePath
	}

	if _, ok := os.LookupEnv("RESTORE"); !ok {
		cfg.HTTP.Restore = *flagRestore
	}

	if _, ok := os.LookupEnv("DATABASE_DSN"); !ok {
		cfg.Dadabase.DSN = *flagDBDSN
	}

	return &cfg, nil
}

func GetAgentConfig() (*Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}

	flagLogLevel := flag.String("l", "debug", "уровень логирования")
	flagAddr := flag.String("a", "localhost:8080", "адрес HTTP эндпоинта сервера сбора метрик")
	flagReportInterval := flag.Int("r", 10, "частота отправки метрик на сервер")
	flagPollInterval := flag.Int("p", 2, "частота опроса метрик")
	flagDBDSN := flag.String("d", "", "строка адреса подключения к БД")
	flagAgentID := flag.String("agent-id", "", "stable agent identifier for PostgreSQL storage")

	flag.Parse()

	if _, ok := os.LookupEnv("LOG_LEVEL"); !ok {
		cfg.App.LogLevel = *flagLogLevel
	}

	if _, ok := os.LookupEnv("ADDRESS"); !ok {
		cfg.Agent.ServerAddr = *flagAddr
	}

	if _, ok := os.LookupEnv("REPORT_INTERVAL"); !ok {
		cfg.Agent.ReportInterval = *flagReportInterval
	}

	if _, ok := os.LookupEnv("POLL_INTERVAL"); !ok {
		cfg.Agent.PollInterval = *flagPollInterval
	}

	if _, ok := os.LookupEnv("DATABASE_DSN"); !ok {
		cfg.Dadabase.DSN = *flagDBDSN
	}

	if _, ok := os.LookupEnv("AGENT_ID"); !ok {
		cfg.Agent.ID = *flagAgentID
	}

	return &cfg, nil
}

func (c *Config) UsePostgres() bool {
	return c.Dadabase.DSN != ""
}

func (c *Config) UseFileStorage() bool {
	return !c.UsePostgres() && c.HTTP.FileStoragePath != ""
}
