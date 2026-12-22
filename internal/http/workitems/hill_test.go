package workitems

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type hillStub struct {
	WorkItemDataSvc
	err   error
	moved bool
}

func (s *hillStub) MoveItemOnHill(context.Context, string, string, string, thunderdome.HillMoveInput,
) (*thunderdome.Item, error) {
	s.moved = true
	return &thunderdome.Item{}, s.err
}

func TestHandleMoveItemOnHill(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	tests := []struct {
		name   string
		body   string
		err    error
		status int
		moved  bool
	}{
		{name: "moves it", body: `{"position":40,"note":"spiked"}`, status: http.StatusOK, moved: true},
		{name: "off the hill", body: `{"position":101}`, status: http.StatusBadRequest},
		{name: "nowhere said", body: `{}`, status: http.StatusBadRequest},
		{name: "charts off", body: `{"position":1}`, err: thunderdome.ErrHillChartsOff,
			status: http.StatusConflict, moved: true},
		{name: "not a standard item", body: `{"position":1}`, err: thunderdome.ErrItemNotOnHill,
			status: http.StatusBadRequest, moved: true},
		{name: "done", body: `{"position":1}`, err: thunderdome.ErrItemDone, status: http.StatusConflict,
			moved: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &hillStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, WorkItemDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", id)
			req.SetPathValue("itemId", id)
			rec := httptest.NewRecorder()

			s.handleMoveItemOnHill()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.moved, stub.moved)
		})
	}
}
