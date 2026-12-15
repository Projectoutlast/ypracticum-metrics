package app

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Projectoutlast/ypracticum-metrics/internal/config"
	"github.com/Projectoutlast/ypracticum-metrics/internal/handler/restapi"
	"github.com/Projectoutlast/ypracticum-metrics/internal/repository/persistent/metric"
	svcMetric "github.com/Projectoutlast/ypracticum-metrics/internal/service/metric"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/httpserver"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/logger"
)

type useCases struct {
	m *svcMetric.UseCase
}

type server struct {
	http *httpserver.Server
}

func RunServer(cfg *config.Config) error {
	l := logger.New(cfg.App.LogLevel)

	metricRepo, err := metric.New(cfg.HTTP.FileStoragePath, cfg.HTTP.Restore)
	if err != nil {
		return err
	}

	uc := initUseCases(cfg, metricRepo)

	s := initServer(cfg, l, uc)
	s.startServer()

	ctx, cancel := context.WithCancel(context.Background())

	wg := sync.WaitGroup{}

	if cfg.HTTP.StoreInterval > 0 {
		wg.Go(func() {
			t := time.NewTicker(time.Duration(cfg.HTTP.StoreInterval) * time.Second)
			defer t.Stop()

			for {
				select {
				case <-ctx.Done():
					l.Debug("server - RunServer - ctx.Done: context done")
					return
				case <-t.C:
					if err := metricRepo.SaveToFile(ctx, cfg.HTTP.FileStoragePath); err != nil {
						l.Error("server - RunServer - metricRepo.SaveToFile: ", "error", err)
						continue
					}

					l.Info("server - RunServer - metricRepo.SaveToFile: success")
				}
			}
		})
	}

	waitForShutdown(s, l)

	cancel()

	wg.Wait()

	if cfg.HTTP.StoreInterval > 0 {
		if err := metricRepo.SaveToFile(ctx, cfg.HTTP.FileStoragePath); err != nil {
			l.Error("server - RunServer - metricRepo.SaveToFile(after wg.Wait()): ", "error", err)

			return err
		}
	}

	return nil
}

func initUseCases(cfg *config.Config, m *metric.Repo) *useCases {
	return &useCases{
		m: svcMetric.New(m, cfg.HTTP.FileStoragePath, cfg.HTTP.StoreInterval == 0),
	}
}

func initServer(cfg *config.Config, l logger.Interface, uc *useCases) server {
	httpServer := httpserver.New(l,
		httpserver.WithAddr(cfg.HTTP.HTTPAddr),
	)

	restapi.NewRouter(httpServer.Mux, uc.m, l)

	return server{http: httpServer}
}

func waitForShutdown(s server, l logger.Interface) {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-interrupt:
		l.Info("app - Run - signal: ", "signal", sig.String())
	case err := <-s.http.Notify():
		l.Error("app - Run - httpServer.Notify", "error", err)
	}

	s.shutdownServer(l)
}

func (s *server) startServer() {
	s.http.Start()
}

func (s *server) shutdownServer(l logger.Interface) {
	if err := s.http.Shutdown(); err != nil {
		l.Error("app - Run - httpServer.Shutdown", "error", err)
	}
}
