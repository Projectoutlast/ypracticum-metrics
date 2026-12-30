package metric

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
)

type FileRepo struct {
	repo *Repo
	path string
	mu sync.Mutex
}

func NewFileRepo(r *Repo, path string) *FileRepo {
	return &FileRepo{repo: r, path: path}
}

func (r *FileRepo) SaveToFile(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	metricsMap, err := r.repo.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("FileRepo - SaveToFile - r.repo.GetAll: %w", err)
	}

	metrics := make([]models.Metrics, 0, len(metricsMap))

	for _, v := range metricsMap {
		if v != nil {
			metrics = append(metrics, *v)
		}
	}

	data, err := json.Marshal(metrics)
	if err != nil {
		return err
	}

	fd, err := os.CreateTemp(filepath.Dir(r.path), ".metrics-*.tmp")
	if err != nil {
		return err
	}

	defer os.Remove(fd.Name())
	defer fd.Close()

	if _, err := fd.Write(data); err != nil {
		return err
	}

	if err := fd.Sync(); err != nil {
		return err
	}

	if err := fd.Close(); err != nil {
		return err
	}

	if err := os.Rename(fd.Name(), r.path); err != nil {
		return err
	}

	return nil
}
