package v1

import (
	"encoding/json"
	"net/http"
	"slices"

	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
)

const maxMetricNameChars = 100

func (r *V1) updateMetrics(w http.ResponseWriter, req *http.Request) {
	mType := req.PathValue("type")
	if !slices.Contains([]string{models.Counter, models.Gauge}, mType) {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	name, err := parseMetricName(req.PathValue("name"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	m, err := parseMetricValue(mType, req.PathValue("value"), name)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	r.m.Update(req.Context(), m)

	w.WriteHeader(http.StatusOK)
}

func (r *V1) update(w http.ResponseWriter, req *http.Request) {
	var m models.Metrics

	dec := json.NewDecoder(req.Body)

	if err := dec.Decode(&m); err != nil {
		r.l.Error("v1 - update - dec.Decode: ", "error", err)

		w.WriteHeader(http.StatusBadRequest)

		return
	}

	if err := m.Validate(); err != nil {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	switch m.MType {
	case models.Counter:
		if m.Delta == nil {
			w.WriteHeader(http.StatusBadRequest)

			return
		}
	case models.Gauge:
		if m.Value == nil {
			w.WriteHeader(http.StatusBadRequest)

			return
		}
	}

	updated := r.m.Update(req.Context(), &m)
	
	data, err := json.Marshal(updated)
	if err != nil {
		r.l.Error("v1 - writeMetric - json.Marshal: ", "error", err)

		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(data); err != nil {
		r.l.Error("v1 - writeMetric - w.Write: ", "error", err)
	}
}
