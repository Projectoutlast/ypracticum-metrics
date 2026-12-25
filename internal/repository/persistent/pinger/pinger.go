package pinger

import (
	"context"
	"errors"
	"fmt"

	"github.com/Projectoutlast/ypracticum-metrics/internal/repository/persistent"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func New(p *pgxpool.Pool) *Repo {
	return &Repo{pool: p}
}

func (r *Repo) Ping(ctx context.Context) error {
	if r.pool == nil {
		return errors.New("database connection is not configured")
	}

	if err := persistent.Retry(ctx, r.pool.Ping); err != nil {
		return fmt.Errorf("PingerRepo - Ping - r.pool.Ping: %w", err)
	}

	return nil
}
