package restapi

import (
	"github.com/Projectoutlast/ypracticum-metrics/internal/handler/restapi/middleware"
	v1 "github.com/Projectoutlast/ypracticum-metrics/internal/handler/restapi/v1"
	"github.com/Projectoutlast/ypracticum-metrics/pkg/logger"
	"github.com/go-chi/chi/v5"
)

func NewRouter(mux *chi.Mux, m v1.Metric, p v1.Pinger, l logger.Interface) {

	mdlwr := middleware.New(l)

	mux.Use(mdlwr.RequestLogger)
	mux.Use(mdlwr.GzipHandle)

	v1.NewRoutes(mux, m, p, l)
}
