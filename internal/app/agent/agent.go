package agent

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
	"uuid"

	"github.com/Projectoutlast/ypracticum-metrics/internal/agent"
	"github.com/Projectoutlast/ypracticum-metrics/internal/config"
	metricRepo "github.com/Projectoutlast/ypracticum-metrics/internal/repository/memory/metric"
	collectorPGRepo "github.com/Projectoutlast/ypracticum-metrics/internal/repository/persistent/collector"
	collectorSvc "github.com/Projectoutlast/ypracticum-metrics/internal/service/collector"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/httpclient"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/logger"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/migrate"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/postgres"
)

type useCases struct {
	c *collectorSvc.UseCase
}

func RunAgent(cfg *config.Config) error {
	l := logger.New(cfg.App.LogLevel)

	pg, err := postgres.New(cfg.Dadabase.DSN)
	if err != nil {
		return err
	}

	defer pg.Close()

	if cfg.Dadabase.DSN != "" {
		if err := migrate.Run(cfg.Dadabase.DSN, l); err != nil {
			return err
		}
	}

	uc := initUseCases(pg, cfg.Dadabase.DSN != "", cfg.Agent.ID)

	client := httpclient.New(httpclient.WithTimeout(20 * time.Second))

	a := agent.New(cfg, client, l, uc.c)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	a.Run(ctx)

	return nil
}

func initUseCases(pg *postgres.Postgres, usePG bool, agentID string) *useCases {
	var c *collectorSvc.UseCase

	if usePG {
		if agentID == "" {
			agentID = uuid.New().String()
		}

		collectorPG := collectorPGRepo.New(pg.Builder, pg.Pool, agentID)

		c = collectorSvc.New(collectorPG)
	} else {
		metricStore, _ := metricRepo.New("", false)

		c = collectorSvc.New(metricStore)
	}

	return &useCases{
		c: c,
	}
}
