package persistent

import (
	"context"
	"fmt"

	"github.com/Projectoutlast/ypracticum-metrics/internal/retry"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func WithTx(
	ctx context.Context,
	pool *pgxpool.Pool,
	fn func(context.Context, pgx.Tx) error,
) error {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	f := func() (bool, error) {
		committing := false

		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := fn(ctx, tx); err != nil {
				return err
			}

			committing = true

			return nil
		})

		if err != nil && committing {
			again := connectionError(err) && pgconn.SafeToRetry(err)
			return again, fmt.Errorf("persistent - WithTx - pgx.BeginFunc: %w", err)
		}

		return connectionError(err), err
	}

	return retry.Do(ctx, f)
}
