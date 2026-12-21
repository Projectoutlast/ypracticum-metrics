package v1

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	models "github.com/Projectoutlast/ypracticum-metrics/internal/model"
	metricrepo "github.com/Projectoutlast/ypracticum-metrics/internal/repository/memory/metric"
	"github.com/Projectoutlast/ypracticum-metrics/internal/service/metric"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/logger"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeMetricUC struct{}

func TestJSONMetricRoutes(t *testing.T) {
	for _, tt := range []struct {
		name   string
		suffix string
	}{
		{name: "without trailing slash"},
		{name: "with trailing slash", suffix: "/"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mux := chi.NewRouter()
			mRepo, _ := metricrepo.New("", false)

			NewRoutes(mux, metric.New(mRepo, "", false), nil, logger.New(""))

			post := func(path, body string) *httptest.ResponseRecorder {
				t.Helper()
				req := httptest.NewRequest(http.MethodPost, path+tt.suffix, strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				resp := httptest.NewRecorder()
				mux.ServeHTTP(resp, req)
				require.Equal(t, http.StatusOK, resp.Code)
				require.Equal(t, "application/json", resp.Header().Get("Content-Type"))
				return resp
			}

			post("/update", `{"id":"PollCount","type":"counter","delta":2}`)
			updated := post("/update", `{"id":"PollCount","type":"counter","delta":3}`)
			require.JSONEq(t, `{"id":"PollCount","type":"counter","delta":5}`, updated.Body.String())

			post("/update", `{"id":"LastGC","type":"gauge","value":12}`)
			updated = post("/update", `{"id":"LastGC","type":"gauge","value":0}`)
			require.JSONEq(t, `{"id":"LastGC","type":"gauge","value":0}`, updated.Body.String())
			resp := post("/value", `{"id":"PollCount","type":"counter"}`)
			require.JSONEq(t, `{"id":"PollCount","type":"counter","delta":5}`, resp.Body.String())
		})
	}
}

func (f *fakeMetricUC) Get(ctx context.Context) (map[string]*models.Metrics, error) {
	return nil, nil
}

func (f *fakeMetricUC) Update(ctx context.Context, metric *models.Metrics) (models.Metrics, error) {
	return *metric, nil
}

func (f *fakeMetricUC) Updates(ctx context.Context, metric []models.Metrics) error {
	return nil
}

func (f *fakeMetricUC) GetByID(ctx context.Context, id string) (*models.Metrics, error) {
	if id == "Alloc" {
		return &models.Metrics{Value: new(34.4)}, nil
	}

	if id == "LastGC" {
		return &models.Metrics{ID: id, MType: models.Gauge, Value: new(1744184459.0)}, nil
	}

	return nil, models.ErrMetricNotFound
}

func testRequest(t *testing.T, ts *httptest.Server, method, path string, body io.Reader) *http.Response {
	req, err := http.NewRequest(method, ts.URL+path, body)
	require.NoError(t, err)

	resp, err := ts.Client().Do(req)
	require.NoError(t, err)

	defer resp.Body.Close()

	return resp
}

func updateMetricsRouter() chi.Router {
	r := chi.NewRouter()

	v := &V1{m: &fakeMetricUC{}, l: logger.New("")}

	r.Post("/update/{type}/{name}/{value}", v.updateMetrics)

	return r
}

func updateRouter() chi.Router {
	r := chi.NewRouter()

	v := &V1{m: &fakeMetricUC{}, l: logger.New("")}

	r.Post("/update", v.update)

	return r
}

func valueRouter() chi.Router {
	r := chi.NewRouter()

	v := &V1{m: &fakeMetricUC{}, l: logger.New("")}

	r.Post("/value", v.metric)

	return r
}

func getMetricsRouter() chi.Router {
	r := chi.NewRouter()

	v := &V1{m: &fakeMetricUC{}, l: logger.New("")}

	r.Get("/value/{type}/{name}", v.getMetric)

	return r
}

func metricsRouter() chi.Router {
	r := chi.NewRouter()

	v := &V1{m: &fakeMetricUC{}, l: logger.New("")}

	r.Get("/", v.metrics)

	return r
}

func TestV1_updateMetrics(t *testing.T) {
	ts := httptest.NewServer(updateMetricsRouter())
	defer ts.Close()

	tests := []struct {
		name   string
		url    string
		method string
		code   int
	}{
		{
			name:   "StatusOk",
			url:    "/update/counter/Alloc/45",
			method: http.MethodPost,
			code:   200,
		},
		{
			name:   "MethodNotAllowed",
			url:    "/update/counter/Alloc/45",
			method: http.MethodPut,
			code:   405,
		},
		{
			name:   "StatusBadRequest(invalid type)",
			url:    "/update/counterr/Alloc/45",
			method: http.MethodPost,
			code:   400,
		},
		{
			name:   "StatusBadRequest(empty name)",
			url:    "/update/counterr//45",
			method: http.MethodPost,
			code:   400,
		},
		{
			name:   "StatusBadRequest(invalid value)",
			url:    "/update/counterr/Alloc/hello",
			method: http.MethodPost,
			code:   400,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := testRequest(t, ts, tt.method, tt.url, nil)
			defer resp.Body.Close()

			assert.Equal(t, tt.code, resp.StatusCode)
		})
	}
}

func TestV1_getMetric(t *testing.T) {
	ts := httptest.NewServer(getMetricsRouter())
	defer ts.Close()

	tests := []struct {
		name   string
		url    string
		method string
		code   int
	}{
		{
			name:   "StatusOk",
			url:    "/value/counter/Alloc",
			method: http.MethodGet,
			code:   200,
		},
		{
			name:   "unknown metric type",
			url:    "/value/evil/Alloc",
			method: http.MethodGet,
			code:   400,
		},
		{
			name:   "empty name",
			url:    "/value//Alloc",
			method: http.MethodGet,
			code:   400,
		},
		{
			name:   "not found",
			url:    "/value/gauge/PreAlloc",
			method: http.MethodGet,
			code:   404,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := testRequest(t, ts, tt.method, tt.url, nil)
			defer resp.Body.Close()

			assert.Equal(t, tt.code, resp.StatusCode)
		})
	}
}

func TestV1_metrics(t *testing.T) {
	ts := httptest.NewServer(metricsRouter())
	defer ts.Close()

	tests := []struct {
		name   string
		url    string
		method string
		code   int
	}{
		{
			name:   "StatusOk",
			url:    "/",
			method: http.MethodGet,
			code:   200,
		},
		{
			name:   "method not allowed",
			url:    "/",
			method: http.MethodPost,
			code:   405,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := testRequest(t, ts, tt.method, tt.url, nil)
			defer resp.Body.Close()

			assert.Equal(t, tt.code, resp.StatusCode)
		})
	}
}

func TestV1_update(t *testing.T) {
	ts := httptest.NewServer(valueRouter())
	defer ts.Close()

	tests := []struct {
		name   string
		url    string
		body   string
		method string
		code   int
	}{
		{
			name:   "StatusOk",
			url:    "/value",
			body:   `{"id": "LastGC","type": "gauge"}`,
			method: http.MethodPost,
			code:   200,
		},
		{
			name:   "MethodNotAllowed",
			url:    "/value",
			body:   `{"id": "LastGC","type": "gauge"}`,
			method: http.MethodPut,
			code:   405,
		},
		{
			name:   "StatusBadRequest(invalid type)",
			url:    "/value",
			body:   `{"id": "LastGC","type": "gaugee"}`,
			method: http.MethodPost,
			code:   400,
		},
		{
			name:   "StatusBadRequest(empty name)",
			url:    "/value",
			body:   `{"id": "","type": "gauge"}`,
			method: http.MethodPost,
			code:   400,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := bytes.NewBuffer([]byte(tt.body))

			resp := testRequest(t, ts, tt.method, tt.url, buf)
			defer resp.Body.Close()

			assert.Equal(t, tt.code, resp.StatusCode, tt.name)
		})
	}
}

func TestV1_value(t *testing.T) {
	ts := httptest.NewServer(updateRouter())
	defer ts.Close()

	tests := []struct {
		name   string
		url    string
		body   string
		method string
		code   int
	}{
		{
			name:   "StatusOk",
			url:    "/update",
			body:   `{"id": "LastGC","type": "gauge","value": 1744184459}`,
			method: http.MethodPost,
			code:   200,
		},
		{
			name:   "MethodNotAllowed",
			url:    "/update",
			body:   `{"id": "LastGC","type": "gauge","value": 1744184459}`,
			method: http.MethodPut,
			code:   405,
		},
		{
			name:   "StatusBadRequest(invalid type)",
			url:    "/update",
			body:   `{"id": "LastGC","type": "gaugee","value": 1744184459}`,
			method: http.MethodPost,
			code:   400,
		},
		{
			name:   "StatusBadRequest(empty name)",
			url:    "/update",
			body:   `{"id": "","type": "gauge","value": 1744184459}`,
			method: http.MethodPost,
			code:   400,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := bytes.NewBuffer([]byte(tt.body))

			resp := testRequest(t, ts, tt.method, tt.url, buf)
			defer resp.Body.Close()

			assert.Equal(t, tt.code, resp.StatusCode, tt.name)
		})
	}
}
