package v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
)

func (r *V1) getMetric(w http.ResponseWriter, req *http.Request) {
	if !slices.Contains([]string{models.Counter, models.Gauge}, req.PathValue("type")) {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	name, err := parseMetricName(req.PathValue("name"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	m, err := r.m.GetByID(req.Context(), name)
	if err != nil {
		if errors.Is(err, models.ErrMetricNotFound) {
			w.WriteHeader(http.StatusNotFound)

			return
		}

		r.l.Error("v1 - getMetric - r.m.GetByID: ", "error", err)

		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	res := metricToString(m)

	if _, err := w.Write([]byte(res)); err != nil {
		r.l.Error("v1 - getMetric - w.Write: ", "error", err)
	}
}

func (r *V1) metric(w http.ResponseWriter, req *http.Request) {
	var m models.Metrics

	dec := json.NewDecoder(req.Body)

	if err := dec.Decode(&m); err != nil {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	if err := m.Validate(); err != nil {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	res, err := r.m.GetByID(req.Context(), m.ID)
	if err != nil {
		if errors.Is(err, models.ErrMetricNotFound) {
			w.WriteHeader(http.StatusNotFound)

			return
		}

		r.l.Error("v1 - metric - r.m.GetByID: ", "error", err)

		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	if res.MType != m.MType {
		w.WriteHeader(http.StatusNotFound)

		return
	}

	data, err := json.Marshal(res)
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

func (r *V1) metrics(w http.ResponseWriter, req *http.Request) {
	m, err := r.m.Get(req.Context())
	if err != nil {
		r.l.Error("v1 - metrics - r.m.Get: ", "error", err)

		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	var res []string

	for k, v := range m {

		val := metricToString(v)

		res = append(res, fmt.Sprintf("%s: %s", k, val))
	}

	metricList := strings.Join(res, "\n\n")

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write([]byte(metricList)); err != nil {
		r.l.Error("v1 - metrics - w.Write: ", "error", err)
	}
}

func metricToString(m *models.Metrics) string {
	var res string

	switch m.MType {
	case models.Counter:
		res = strconv.Itoa(int(*m.Delta))
	case models.Gauge:
		res = strconv.FormatFloat(*m.Value, 'f', -1, 64)
	}

	return res
}
