package v1

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Projectoutlast/ypracticum-metrics/internal/handler/restapi/v1/mock"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestV1_pingSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	p := mock.NewMockPinger(ctrl)

	p.EXPECT().Ping(gomock.Any()).Return(nil)

	api := &V1{p: p}

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)

	w := httptest.NewRecorder()

	api.ping(w, req)

	res := w.Result()

	assert.Equal(t, res.StatusCode, 200)

	defer res.Body.Close()
}

func TestV1_pingFailed(t *testing.T) {
	ctrl := gomock.NewController(t)
	p := mock.NewMockPinger(ctrl)

	p.EXPECT().Ping(gomock.Any()).Return(fmt.Errorf("something went wrong"))

	l := mock.NewMockInterface(ctrl)

	l.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any())

	api := &V1{p: p, l: l}

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)

	w := httptest.NewRecorder()

	api.ping(w, req)

	res := w.Result()

	assert.Equal(t, res.StatusCode, 500)

	defer res.Body.Close()
}
