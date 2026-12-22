package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptrace"
	"sync/atomic"
	"time"

	"github.com/Projectoutlast/ypracticum-metrics/internal/config"
	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
	"github.com/Projectoutlast/ypracticum-metrics/internal/retry"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/httpclient"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/logger"
)

const (
	_defaultPollInterval   = 2 * time.Second
	_defaultReportInterval = 10 * time.Second
)

type Collector interface {
	Collect(ctx context.Context) error
	Consume(ctx context.Context, id string, sent int64) error
	Get(ctx context.Context) ([]*models.Metrics, error)
}

type Agent struct {
	*httpclient.HTTPClient

	serverAddr string

	reportInterval time.Duration
	pollInterval   time.Duration

	c      Collector
	logger logger.Interface
}

func New(
	cfg *config.Config,
	client *httpclient.HTTPClient,
	l logger.Interface,
	c Collector,
) *Agent {
	pollInterval := _defaultPollInterval
	reportInterval := _defaultReportInterval

	if cfg.Agent.PollInterval > 0 {
		pollInterval = time.Duration(cfg.Agent.PollInterval) * time.Second
	}

	if cfg.Agent.ReportInterval > 0 {
		reportInterval = time.Duration(cfg.Agent.ReportInterval) * time.Second
	}

	return &Agent{
		HTTPClient:     client,
		serverAddr:     cfg.Agent.ServerAddr,
		pollInterval:   pollInterval,
		reportInterval: reportInterval,
		c:              c,
		logger:         l,
	}
}

func (a *Agent) Run(ctx context.Context) {
	go a.pollLoop(ctx)

	a.reportLoop(ctx)
}

func (a *Agent) pollLoop(ctx context.Context) {
	t := time.NewTicker(a.pollInterval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			a.logger.Debug("agent - Run - ctx.Done: context done")
			return
		case <-t.C:
			if err := a.collect(ctx); err != nil {
				a.logger.Error("agent - Run - a.collect: ", "error", err)

				continue
			}

			a.logger.Info("agent - Run - a.collect: success")
		}
	}
}

func (a *Agent) reportLoop(ctx context.Context) {
	t := time.NewTicker(a.reportInterval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			a.logger.Debug("agent - Run - ctx.Done: context done")
			return
		case <-t.C:
			if err := a.update(ctx); err != nil {
				a.logger.Error("agent - Run - a.update: ", "error", err)
				continue
			}

			a.logger.Info("agent - Run - a.update: success")
		}
	}
}

func (a *Agent) collect(ctx context.Context) error {
	if err := a.c.Collect(ctx); err != nil {
		return err
	}

	return nil
}

func (a *Agent) update(ctx context.Context) error {
	metrics, err := a.c.Get(ctx)
	if err != nil {
		return fmt.Errorf("agent - update - a.m.Get: %w", err)
	}

	if len(metrics) < 1 {
		return nil
	}

	data, err := json.Marshal(metrics)
	if err != nil {
		a.logger.Error("agent - update - json.Marshal: ", "error", err)

		return err
	}

	gzipData, err := compress(data)
	if err != nil {
		a.logger.Error("agent - update - compress: ", "error", err)

		return err
	}

	if err := a.postUpdates(ctx, gzipData); err != nil {
		return err
	}

	for _, m := range metrics {
		if m.MType != models.Counter || m.Delta == nil || *m.Delta == 0 {
			continue
		}

		if err := a.c.Consume(ctx, m.ID, *m.Delta); err != nil {
			return fmt.Errorf("agent - update - a.c.Consume: %w", err)
		}
	}

	return nil
}

func (a *Agent) postUpdates(ctx context.Context, data []byte) error {
	url := fmt.Sprintf("http://%s/updates", a.serverAddr)

	f := func() (bool, error) {
		var gettingConn, gotConn atomic.Bool

		trace := &httptrace.ClientTrace{
			GetConn: func(string) {
				gettingConn.Store(true)
			},
			GotConn: func(httptrace.GotConnInfo) {
				gotConn.Store(true)
			},
		}

		reqCtx := httptrace.WithClientTrace(ctx, trace)

		req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, url, bytes.NewReader(data))
		if err != nil {
			return false, fmt.Errorf("agent - update - http.NewRequestWithContext: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Content-Encoding", "gzip")

		resp, err := a.Client.Do(req)
		if err != nil {
			waitTimeout := gettingConn.Load() && errors.Is(err, context.DeadlineExceeded)
			again := !gotConn.Load() && (retry.DialError(err) || waitTimeout)

			return again, fmt.Errorf("agent - update - a.Client.Do: %w", err)
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return false, fmt.Errorf("agent - update - status: %d", resp.StatusCode)
		}

		return false, nil
	}

	return retry.Do(ctx, f)
}
