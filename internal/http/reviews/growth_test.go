package reviews

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type growthStub struct {
	GrowthDataSvc
	err   error
	whose *string
}

func (s growthStub) Rate(_ context.Context, _ string, _ string, userID string, _ string, _ int) error {
	*s.whose = userID
	return s.err
}

func (s growthStub) AddAction(_ context.Context, _ string, _ string, userID string,
	_ thunderdome.GrowthActionInput,
) error {
	*s.whose = userID
	return s.err
}

func (s growthStub) Profile(context.Context, string, string, string) (*thunderdome.GrowthProfile, error) {
	return &thunderdome.GrowthProfile{}, nil
}

func TestGrowthHandlers(t *testing.T) {
	rating := `{"competencyId":"` + otherUserID + `","level":2}`
	tests := []struct {
		name   string
		action bool
		body   string
		err    error
		status int
		whose  string
	}{
		{name: "one's own", body: rating, status: http.StatusOK, whose: ownerUserID},
		{name: "someone else's", body: `{"userId":"` + otherUserID + `","competencyId":"` + otherUserID + `","level":1}`,
			status: http.StatusOK, whose: otherUserID},
		{name: "a level too high", body: strings.Replace(rating, ":2", ":11", 1), status: http.StatusBadRequest},
		{name: "not theirs to rate", body: rating, err: thunderdome.ErrGrowthReadOnly, status: http.StatusForbidden},
		{name: "an action", action: true, body: `{"title":"Give a talk"}`, status: http.StatusOK, whose: ownerUserID},
		{name: "a blank action", action: true, body: `{"title":"  "}`, status: http.StatusBadRequest},
		{name: "a bad date", action: true, body: `{"title":"x","dueDate":"soon"}`, status: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			whose := ""
			s := &Service{
				Logger:        otelzap.New(zap.NewNop()),
				GrowthDataSvc: growthStub{err: tt.err, whose: &whose},
			}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID))
			req.SetPathValue("orgId", scopeOrgID)
			handler := s.handleRateGrowth()
			if tt.action {
				handler = s.handleAddGrowthAction()
			}
			res := httptest.NewRecorder()
			handler(res, req)

			assert.Equal(t, tt.status, res.Code, res.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.whose, whose)
			}
		})
	}
}
