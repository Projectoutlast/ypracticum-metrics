package v1

import (
	"github.com/Projectoutlast/ypracticum-metrics/pkg/logger"
	"github.com/go-chi/chi/v5"
)

func NewRoutes(mux *chi.Mux, m Metric, p Pinger, l logger.Interface) {
	h := &V1{m: m, p: p, l: l}

	mux.Get("/ping", h.ping)
	mux.Get("/", h.metrics)
	mux.Post("/update/{type}/{name}/{value}", h.updateMetrics)
	mux.Post("/update", h.update)
	mux.Post("/update/", h.update)
	mux.Post("/updates", h.updates)
	mux.Post("/updates/", h.updates)
	mux.Post("/value", h.metric)
	mux.Post("/value/", h.metric)
	mux.Get("/value/{type}/{name}", h.getMetric)
}
