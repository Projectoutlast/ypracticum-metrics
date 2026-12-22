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
}

type FileSaver interface {
	SaveToFile(ctx context.Context) error
}

type UseCase struct {
	repo      Repository
	fileSaver FileSaver
}

func New(r Repository, f FileSaver) *UseCase {
	return &UseCase{repo: r, fileSaver: f}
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

	return metrics, uc.saveToFile(ctx)
}

func (uc *UseCase) Updates(ctx context.Context, metrics []models.Metrics) error {
	if err := uc.repo.Updates(ctx, metrics); err != nil {
		return fmt.Errorf("MetricUseCase - Updates - uc.repo.Updates: %w", err)
	}

	return uc.saveToFile(ctx)
}

func (uc *UseCase) saveToFile(ctx context.Context) error {
	if uc.fileSaver == nil {
		return nil
	}

	if err := uc.fileSaver.SaveToFile(ctx); err != nil {
		return errors.Join(err, models.ErrSaveToFile)
	}

	return nil
}
