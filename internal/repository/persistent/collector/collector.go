package collector

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	builder squirrel.StatementBuilderType
	pool    *pgxpool.Pool
	agentID string
}

func New(b squirrel.StatementBuilderType, p *pgxpool.Pool, agentID string) *Repo {
	return &Repo{builder: b, pool: p, agentID: agentID}
}

func (r *Repo) Collect(ctx context.Context, metrics map[string]*models.Metrics) error {
	for _, m := range metrics {
		q := r.builder.
			Insert("agent_metrics").
			Columns("agent_id, id, metric_type, delta, value").
			Values(r.agentID, m.ID, m.MType, m.Delta, m.Value)

		switch m.MType {
		case models.Counter:
			q = q.Suffix(`
				ON CONFLICT (agent_id, id) DO UPDATE SET
					delta = COALESCE(agent_metrics.delta, 0) + EXCLUDED.delta,
					updated_at = NOW()
			`)
		case models.Gauge:
			q = q.Suffix(`
				ON CONFLICT (agent_id, id) DO UPDATE SET
					value = EXCLUDED.value,
					updated_at = NOW()
			`)
		}

		sql, args, err := q.ToSql()
		if err != nil {
			return fmt.Errorf("PgCollectorRepo - Collect - q.ToSql: %w", err)
		}

		if _, err := r.pool.Exec(ctx, sql, args...); err != nil {
			return fmt.Errorf("PgCollectorRepo - Collect - r.pool.Exec: %w", err)
		}
	}

	return nil
}

func (r *Repo) Consume(ctx context.Context, id string, sent int64) error {
	sql, args, err := r.builder.
		Update("agent_metrics").
		Set("delta", squirrel.Expr("GREATEST(delta - ?, 0)", sent)).
		Set("updated_at", squirrel.Expr("now()")).
		Where(squirrel.Eq{
			"agent_id":    r.agentID,
			"id":          id,
			"metric_type": models.Counter,
		}).
		Where("delta IS NOT NULL").
		ToSql()
	if err != nil {
		return fmt.Errorf("PgCollectorRepo - Consume - r.builder: %w", err)
	}

	if _, err := r.pool.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("PgCollectorRepo - Consume - r.pool.Exec: %w", err)
	}

	return nil
}

func (r *Repo) GetAll(ctx context.Context) (map[string]*models.Metrics, error) {
	sql, args, err := r.builder.
		Select("id, metric_type, delta, value").
		From("agent_metrics").
		Where(squirrel.Eq{"agent_id": r.agentID}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("PgCollectorRepo - GetAll - r.builder: %w", err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("PgCollectorRepo - GetAll - r.pool.Query: %w", err)
	}

	defer rows.Close()

	res := make(map[string]*models.Metrics)

	for rows.Next() {
		var m models.Metrics

		if err := rows.Scan(&m.ID, &m.MType, &m.Delta, &m.Value); err != nil {
			return nil, fmt.Errorf("PgCollectorRepo - GetAll - rows.Scan: %w", err)
		}

		res[m.ID] = &m

	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("PgCollectorRepo - GetAll - rows.Err: %w", err)
	}

	return res, nil
}
