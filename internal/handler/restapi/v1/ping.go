package v1

import (
	"net/http"
)

func (r *V1) ping(w http.ResponseWriter, req *http.Request) {
	if err := r.p.Ping(req.Context()); err != nil {
		r.l.Error("v1 - ping - r.p.Ping: ", "error", err)

		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	w.WriteHeader(http.StatusOK)
}
