package v1

import (
	"context"

	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/logger"
)

type Metric interface {
	Get(ctx context.Context) (map[string]*models.Metrics, error)
	GetByID(ctx context.Context, id string) (*models.Metrics, error)
	Update(ctx context.Context, metric *models.Metrics) (models.Metrics, error)
	Updates(ctx context.Context, metrics []models.Metrics) error
}

type Pinger interface {
	Ping(ctx context.Context) error
}

type V1 struct {
	m Metric
	p Pinger
	l logger.Interface
}
