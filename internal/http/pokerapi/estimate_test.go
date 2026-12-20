package pokerapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type estimateSvcStub struct {
	IntegrationSvc
	called bool
}

func (s *estimateSvcStub) GameEstimates(context.Context, string) (thunderdome.GameEstimates, error) {
	s.called = true
	return thunderdome.GameEstimates{}, nil
}

func (s *estimateSvcStub) QueueEstimate(context.Context, string, string, string) error {
	s.called = true
	return nil
}

type facilitationStub struct{ refused error }

func (s facilitationStub) CanAddStories(context.Context, string, string) error { return s.refused }

func TestPokerEstimatesAreForFacilitators(t *testing.T) {
	validate = validator.New()

	for name, refused := range map[string]error{"a facilitator": nil, "anyone else": errors.New("no")} {
		t.Run(name, func(t *testing.T) {
			for _, handler := range []func(*Service, gameFacilitation) http.HandlerFunc{
				(*Service).handleGetPokerEstimates, (*Service).handleSendPokerEstimate,
			} {
				stub := &estimateSvcStub{}
				s := &Service{IntegrationSvc: stub, Logger: otelzap.New(zap.NewNop())}
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.SetPathValue("battleId", childID)
				req.SetPathValue("planId", childID)
				req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID))
				res := httptest.NewRecorder()

				handler(s, facilitationStub{refused: refused})(res, req)

				assert.Equal(t, refused == nil, stub.called)
				if refused != nil {
					assert.Equal(t, http.StatusForbidden, res.Code)
				}
			}
		})
	}
}
