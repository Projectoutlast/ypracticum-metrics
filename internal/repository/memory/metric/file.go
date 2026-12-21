package metric

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
)

func (r *Repo) SaveToFile(ctx context.Context, filePath string) error {
	r.saveMu.Lock()
	defer r.saveMu.Unlock()

	metricsMap, err := r.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("MemoryMetricRepo - SaveToFile - r.GetAll: %w", err)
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

	fd, err := os.CreateTemp(filepath.Dir(filePath), ".metrics-*.tmp")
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

	if err := os.Rename(fd.Name(), filePath); err != nil {
		return err
	}

	return nil
}
