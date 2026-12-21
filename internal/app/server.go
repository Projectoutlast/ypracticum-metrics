package app

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/Projectoutlast/ypracticum-metrics/internal/config"
	"github.com/Projectoutlast/ypracticum-metrics/internal/handler/restapi"
	"github.com/Projectoutlast/ypracticum-metrics/internal/repository/memory/metric"
	metricPGRepo "github.com/Projectoutlast/ypracticum-metrics/internal/repository/persistent/metric"
	pingerRepo "github.com/Projectoutlast/ypracticum-metrics/internal/repository/persistent/pinger"
	svcMetric "github.com/Projectoutlast/ypracticum-metrics/internal/service/metric"
	svcPinger "github.com/Projectoutlast/ypracticum-metrics/internal/service/pinger"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/httpserver"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/logger"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/migrate"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

type useCases struct {
	m *svcMetric.UseCase
	p *svcPinger.UseCase
}

type server struct {
	http *httpserver.Server
}

func RunServer(cfg *config.Config) error {
	l := logger.New(cfg.App.LogLevel)

	usePG := cfg.UsePostgres()
	useFile := cfg.UseFileStorage()

	var (
		builder    squirrel.StatementBuilderType
		pool       *pgxpool.Pool
		metricRepo *metric.Repo
	)

	if usePG {
		pg, err := postgres.New(cfg.Dadabase.DSN)
		if err != nil {
			return err
		}

		defer pg.Close()

		if err := migrate.Run(cfg.Dadabase.DSN, l); err != nil {
			return err
		}

		builder = pg.Builder
		pool = pg.Pool
	} else {
		var err error

		metricRepo, err = metric.New(cfg.HTTP.FileStoragePath, useFile && cfg.HTTP.Restore)
		if err != nil {
			return err
		}
	}

	uc := initUseCases(cfg, builder, pool, metricRepo)

	s := initServer(cfg, l, uc)
	s.startServer()

	ctx, cancel := context.WithCancel(context.Background())

	wg := sync.WaitGroup{}

	if useFile && cfg.HTTP.StoreInterval > 0 {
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

	if useFile && cfg.HTTP.StoreInterval > 0 {
		shutdownCtx, shutdownCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)

		defer shutdownCancel()

		if err := metricRepo.SaveToFile(shutdownCtx, cfg.HTTP.FileStoragePath); err != nil {
			l.Error("server - RunServer - metricRepo.SaveToFile(after wg.Wait()): ", "error", err)

			return err
		}
	}

	return nil
}

func initUseCases(
	cfg *config.Config,
	b squirrel.StatementBuilderType,
	pool *pgxpool.Pool,
	m *metric.Repo,
) *useCases {
	var serviceMetric *svcMetric.UseCase

	if cfg.UsePostgres() {
		pg := metricPGRepo.New(b, pool)
		serviceMetric = svcMetric.New(pg, "", false)
	} else {
		serviceMetric = svcMetric.New(
			m,
			cfg.HTTP.FileStoragePath,
			cfg.UseFileStorage() && cfg.HTTP.StoreInterval == 0,
		)
	}

	return &useCases{
		m: serviceMetric,
		p: svcPinger.New(pingerRepo.New(pool)),
	}
}

func initServer(cfg *config.Config, l logger.Interface, uc *useCases) server {
	httpServer := httpserver.New(l,
		httpserver.WithAddr(cfg.HTTP.HTTPAddr),
	)

	restapi.NewRouter(httpServer.Mux, uc.m, uc.p, l)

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
