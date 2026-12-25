package metric

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/Masterminds/squirrel"
	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
	"github.com/Projectoutlast/ypracticum-metrics/internal/repository/persistent"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	builder squirrel.StatementBuilderType
	pool    *pgxpool.Pool
}

func New(b squirrel.StatementBuilderType, p *pgxpool.Pool) *Repo {
	return &Repo{builder: b, pool: p}
}

func (r *Repo) GetByID(ctx context.Context, id string) (*models.Metrics, error) {
	q, args, err := r.builder.
		Select("id, metric_type, delta, value").
		From("metrics").
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("PgMetricRepo - GetByID - r.builder: %w", err)
	}

	var m models.Metrics

	err = persistent.Retry(ctx, func(ctx context.Context) error {
		return r.pool.QueryRow(ctx, q, args...).Scan(
			&m.ID, &m.MType, &m.Delta, &m.Value,
		)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrMetricNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("PgMetricRepo - GetByID - r.pool.QueryRow: %w", err)
	}

	return &m, nil
}

func (r *Repo) GetAll(ctx context.Context) (map[string]*models.Metrics, error) {
	sql, args, err := r.builder.
		Select("id, metric_type, delta, value").
		From("metrics").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("PgMetricRepo - GetAll - r.builder: %w", err)
	}

	result := make(map[string]*models.Metrics)

	err = persistent.Retry(ctx, func(ctx context.Context) error {
		rows, err := r.pool.Query(ctx, sql, args...)
		if err != nil {
			return fmt.Errorf("PgMetricRepo - GetAll - r.pool.Query: %w", err)
		}

		defer rows.Close()

		metrics := make(map[string]*models.Metrics)

		for rows.Next() {
			var m models.Metrics

			if err := rows.Scan(&m.ID, &m.MType, &m.Delta, &m.Value); err != nil {
				return fmt.Errorf("PgMetricRepo - GetAll - rows.Scan: %w", err)
			}

			metrics[m.ID] = &m

		}

		if err := rows.Err(); err != nil {
			return fmt.Errorf("PgMetricRepo - GetAll - rows.Err: %w", err)
		}

		result = metrics

		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *Repo) Update(ctx context.Context, metric *models.Metrics) (models.Metrics, error) {
	q, args, err := r.builder.
		Insert("metrics").
		Columns("id, metric_type, delta, value").
		Values(metric.ID, metric.MType, metric.Delta, metric.Value).
		Suffix(`
		ON CONFLICT (id) DO UPDATE SET
			delta = metrics.Delta + EXCLUDED.delta,
			value = EXCLUDED.value,
			updated_at = NOW()
		WHERE metrics.metric_type = EXCLUDED.metric_type
		RETURNING id, metric_type, delta, value
	`).
		ToSql()
	if err != nil {
		return models.Metrics{}, fmt.Errorf("PgMetricRepo - Update - r.builder: %w", err)
	}

	var m models.Metrics

	err = persistent.WithTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, q, args...).Scan(&m.ID, &m.MType, &m.Delta, &m.Value)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Metrics{}, models.ErrMetricTypeConflict
	}
	if err != nil {
		return models.Metrics{}, fmt.Errorf("PgMetricRepo - Update - tx.QueryRow: %w", err)
	}

	return m, nil
}

func (r *Repo) Updates(ctx context.Context, metrics []models.Metrics) error {
	slices.SortStableFunc(metrics, func(a, b models.Metrics) int {
		return cmp.Compare(a.ID, b.ID)
	})

	err := persistent.WithTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		for _, m := range metrics {
			q, args, err := r.builder.
				Insert("metrics").
				Columns("id, metric_type, delta, value").
				Values(m.ID, m.MType, m.Delta, m.Value).
				Suffix(`
				ON CONFLICT (id) DO UPDATE SET
					delta = metrics.Delta + EXCLUDED.delta,
					value = EXCLUDED.value,
					updated_at = NOW()
				WHERE metrics.metric_type = EXCLUDED.metric_type
			`).
				ToSql()
			if err != nil {
				return fmt.Errorf("PgMetricRepo - Updates - r.builder: %w", err)
			}

			tag, err := tx.Exec(ctx, q, args...)
			if err != nil {
				return fmt.Errorf("PgMetricRepo - Updates - tx.Exec: %w", err)
			}

			if tag.RowsAffected() == 0 {
				return fmt.Errorf("metric %s: %w", m.ID, models.ErrMetricTypeConflict)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("PgMetricRepo - Updates - persistent.WithTx: %w", err)
	}

	return nil
}
