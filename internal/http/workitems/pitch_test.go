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

type pitchStub struct {
	WorkItemDataSvc
	err   error
	saved thunderdome.ItemPitchPatch
}

func (s *pitchStub) SetItemPitch(_ context.Context, _ string, _ string, _ string,
	patch thunderdome.ItemPitchPatch,
) (*thunderdome.Item, error) {
	s.saved = patch
	return &thunderdome.Item{}, s.err
}

func TestHandleSetItemPitch(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "saves it", status: http.StatusOK},
		{name: "not a pitch", err: thunderdome.ErrItemNotPitch, status: http.StatusBadRequest},
		{name: "not ready", err: thunderdome.ErrPitchNotReady, status: http.StatusBadRequest},
		{name: "pitches off", err: thunderdome.ErrPitchesOff, status: http.StatusConflict},
		{name: "in a cycle", err: thunderdome.ErrPitchInCycle, status: http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &pitchStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, WorkItemDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(`{"appetite":"big"}`))
			req.SetPathValue("projectId", id)
			req.SetPathValue("itemId", id)
			rec := httptest.NewRecorder()

			s.handleSetItemPitch()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, "big", *stub.saved.Appetite)
		})
	}
}

type niceToHaveStub struct {
	WorkItemDataSvc
	err   error
	saved bool
}

func (s *niceToHaveStub) SetItemNiceToHave(_ context.Context, _ string, _ string, _ string, niceToHave bool,
) (*thunderdome.Item, error) {
	s.saved = niceToHave
	return &thunderdome.Item{}, s.err
}

func TestHandleSetItemNiceToHave(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "marks it", status: http.StatusOK},
		{name: "not a scope", err: thunderdome.ErrItemNotScope, status: http.StatusBadRequest},
		{name: "pitches off", err: thunderdome.ErrPitchesOff, status: http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &niceToHaveStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, WorkItemDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(`{"niceToHave":true}`))
			req.SetPathValue("projectId", id)
			req.SetPathValue("itemId", id)
			rec := httptest.NewRecorder()

			s.handleSetItemNiceToHave()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.True(t, stub.saved)
		})
	}
}
