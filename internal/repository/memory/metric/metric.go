package metric

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"

	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
)

type Repo struct {
	db map[string]*models.Metrics
	mu sync.Mutex
}

func New(filePath string, restore bool) (*Repo, error) {
	repo := &Repo{db: make(map[string]*models.Metrics)}

	if restore {
		if err := repo.Restore(filePath); err != nil {
			return nil, err
		}
	}

	return repo, nil
}

func (r *Repo) Restore(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}

		return err
	}

	var metrics []models.Metrics

	if err := json.Unmarshal(data, &metrics); err != nil {
		return err
	}

	res := make(map[string]*models.Metrics, len(metrics))

	for _, m := range metrics {
		r := &models.Metrics{ID: m.ID, MType: m.MType}

		switch m.MType {
		case models.Counter:
			if m.Delta != nil {
				res := *m.Delta

				r.Delta = new(res)
			}
		case models.Gauge:
			r.Value = m.Value
		}

		res[r.ID] = r
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.db = res

	return nil
}

func (r *Repo) GetByID(ctx context.Context, id string) (*models.Metrics, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	m, ok := r.db[id]
	if !ok {
		return nil, models.ErrMetricNotFound
	}

	snapshot := *m
	return &snapshot, nil
}

func (r *Repo) GetAll(ctx context.Context) (map[string]*models.Metrics, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	res := make(map[string]*models.Metrics, len(r.db))

	for k, v := range r.db {
		if v == nil {
			res[k] = nil
			continue
		}

		metric := *v

		if v.Delta != nil {
			metric.Delta = new(*v.Delta)
		}

		if v.Value != nil {
			metric.Value = new(*v.Value)
		}

		res[k] = &metric
	}

	return res, nil
}

func (r *Repo) Update(ctx context.Context, metric *models.Metrics) (models.Metrics, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.updateLocked(metric), nil
}

func (r *Repo) Updates(ctx context.Context, metrics []models.Metrics) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	types := make(map[string]string)

	for _, m := range metrics {
		typ, seen := types[m.ID]
		if stored, ok := r.db[m.ID]; ok {
			typ, seen = stored.MType, true
		}

		if seen && typ != m.MType {
			return fmt.Errorf("metric %s: %w", m.ID, models.ErrMetricTypeConflict)
		}

		types[m.ID] = m.MType
	}

	for _, m := range metrics {
		r.updateLocked(&m)
	}

	return nil
}

func (r *Repo) Collect(ctx context.Context, metrics map[string]*models.Metrics) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for k, v := range metrics {
		if _, ok := r.db[k]; !ok {
			r.db[k] = v

			continue
		}

		curr := r.db[k]

		switch curr.MType {
		case models.Counter:
			if curr.Delta != nil && v.Delta != nil {
				res := *curr.Delta + *v.Delta

				curr.Delta = new(res)
			}
		case models.Gauge:
			curr.Value = v.Value
		}

		r.db[k] = curr
	}

	return nil
}

func (r *Repo) Consume(ctx context.Context, id string, sent int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	curr, ok := r.db[id]
	if !ok || curr.Delta == nil {
		return nil
	}

	res := max(*curr.Delta-sent, 0)

	curr.Delta = new(res)

	return nil
}

func (r *Repo) updateLocked(metric *models.Metrics) models.Metrics {
	m, ok := r.db[metric.ID]
	if !ok {
		r.db[metric.ID] = metric

		return *metric
	}

	switch m.MType {
	case models.Counter:
		if m.Delta != nil && metric.Delta != nil {
			res := *m.Delta + *metric.Delta

			m.Delta = new(res)
		}
	case models.Gauge:
		m.Value = metric.Value
	}

	return *m
}
