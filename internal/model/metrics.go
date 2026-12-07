package models

import (
	"errors"
	"slices"
)

const (
	Counter = "counter"
	Gauge   = "gauge"

	maxMetricNameChars = 100
)

// NOTE: Не усложняем пример, вводя иерархическую вложенность структур.
// Органичиваясь плоской моделью.
// Delta и Value объявлены через указатели,
// что бы отличать значение "0", от не заданного значения
// и соответственно не кодировать в структуру.
type Metrics struct {
	ID    string   `json:"id"`
	MType string   `json:"type"`
	Delta *int64   `json:"delta,omitempty"`
	Value *float64 `json:"value,omitempty"`
	Hash  string   `json:"-"`
}

func (m *Metrics) Validate() error {
	if m.ID == "" {
		return errors.New("metric name are required")
	}

	if len(m.ID) > maxMetricNameChars {
		return errors.New("metrict name length must be less than or equal 100 letters")
	}

	if !slices.Contains([]string{Counter, Gauge}, m.MType) {
		return errors.New("metrict type name must be counter or gauge")
	}

	return nil
}
