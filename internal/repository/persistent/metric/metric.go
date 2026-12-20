package metric

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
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

	if err := r.pool.QueryRow(ctx, q, args...).Scan(&m.ID, &m.MType, &m.Delta, &m.Value); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrMetricNotFound
		}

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

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("PgMetricRepo - GetAll - r.pool.Query: %w", err)
	}

	defer rows.Close()

	res := make(map[string]*models.Metrics)

	for rows.Next() {
		var m models.Metrics

		if err := rows.Scan(&m.ID, &m.MType, &m.Delta, &m.Value); err != nil {
			return nil, fmt.Errorf("PgMetricRepo - GetAll - rows.Scan: %w", err)
		}

		res[m.ID] = &m

	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("PgMetricRepo - GetAll - rows.Err: %w", err)
	}

	return res, nil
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

	if err := r.pool.QueryRow(ctx, q, args...).Scan(
		&m.ID, &m.MType, &m.Delta, &m.Value,
	); err != nil {
		return models.Metrics{}, fmt.Errorf("PgMetricRepo - Update - r.pool.QueryRow: %w", err)
	}

	return m, nil
}

// To match the interface.
func (r *Repo) SaveToFile(ctx context.Context, filePath string) error {
	return nil
}
