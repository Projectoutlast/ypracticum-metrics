package v1

import (
	"context"
	"net/http"
	"time"
)

func (r *V1) ping(w http.ResponseWriter, req *http.Request) {
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	if err := r.p.Ping(ctx); err != nil {
		r.l.Error("v1 - ping - r.p.Ping: ", "error", err)

		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	w.WriteHeader(http.StatusOK)
}
