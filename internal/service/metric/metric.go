package metric

import (
	"context"
	"errors"
	"fmt"

	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
)

type Repository interface {
	GetByID(ctx context.Context, id string) (*models.Metrics, error)
	GetAll(ctx context.Context) (map[string]*models.Metrics, error)
	Update(ctx context.Context, metric *models.Metrics) (models.Metrics, error)
	Updates(ctx context.Context, metrics []models.Metrics) error
	SaveToFile(ctx context.Context, filePath string) error
}

type UseCase struct {
	repo Repository

	filePath   string
	saveToFile bool
}

func New(r Repository, filePath string, saveToFile bool) *UseCase {
	return &UseCase{repo: r, filePath: filePath, saveToFile: saveToFile && filePath != ""}
}

func (uc *UseCase) Get(ctx context.Context) (map[string]*models.Metrics, error) {
	return uc.repo.GetAll(ctx)
}

func (uc *UseCase) GetByID(ctx context.Context, id string) (*models.Metrics, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *UseCase) Update(ctx context.Context, metric *models.Metrics) (models.Metrics, error) {
	metrics, err := uc.repo.Update(ctx, metric)
	if err != nil {
		return models.Metrics{}, fmt.Errorf("MetricUseCase - Update - uc.repo.Update: %w", err)
	}

	if uc.saveToFile {
		if err := uc.repo.SaveToFile(ctx, uc.filePath); err != nil {
			return metrics, errors.Join(err, models.ErrSaveToFile)
		}
	}

	return metrics, nil
}

func (uc *UseCase) Updates(ctx context.Context, metrics []models.Metrics) error {
	if err := uc.repo.Updates(ctx, metrics); err != nil {
		return fmt.Errorf("MetricUseCase - Updates - uc.repo.Updates: %w", err)
	}

	if uc.saveToFile {
		if err := uc.repo.SaveToFile(ctx, uc.filePath); err != nil {
			return errors.Join(err, models.ErrSaveToFile)
		}
	}

	return nil
}
