package agent

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Projectoutlast/ypracticum-metrics/internal/agent"
	"github.com/Projectoutlast/ypracticum-metrics/internal/config"
	metricRepo "github.com/Projectoutlast/ypracticum-metrics/internal/repository/persistent/metric"
	collectorSvc "github.com/Projectoutlast/ypracticum-metrics/internal/service/collector"
	metricSvc "github.com/Projectoutlast/ypracticum-metrics/internal/service/metric"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/httpclient"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/logger"
)

type useCases struct {
	c *collectorSvc.UseCase
	m *metricSvc.UseCase
}

func RunAgent(cfg *config.Config) error {
	l := logger.New(cfg.App.LogLevel)

	uc, err := initUseCases()
	if err != nil {
		return err
	}

	client := httpclient.New()

	a := agent.New(cfg, client, l, uc.c, uc.m)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	a.Run(ctx)

	return nil
}

func initUseCases() (*useCases, error) {
	metricStore, err := metricRepo.New("", false)
	if err != nil {
		return nil, err
	}

	return &useCases{
		c: collectorSvc.New(metricStore),
		m: metricSvc.New(metricStore, "", false),
	}, nil
}
