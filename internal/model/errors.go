package models

import "errors"

var (
	ErrMetricNotFound     = errors.New("metric not found")
	ErrSaveToFile         = errors.New("save to file failed")
	ErrMetricTypeConflict = errors.New("metric type conflict")
)
