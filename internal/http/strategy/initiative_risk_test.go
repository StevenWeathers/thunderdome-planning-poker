package strategy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type initiativeRiskStub struct {
	InitiativeDataSvc
	err    error
	linked []string
}

func (s *initiativeRiskStub) LinkInitiativeRisk(_ context.Context, _ thunderdome.InitiativeScope,
	_ thunderdome.ItemViewer, initiativeID string, riskID string) error {
	s.linked = []string{initiativeID, riskID}

	return s.err
}

func TestHandleInitiativeRiskAdd(t *testing.T) {
	const teamID = "5e0a3f0d-6c22-4d0c-9d0b-2f4b3c0b9a11"
	const initiativeID = "0b6fbb6e-4f5c-4ce4-8f2a-0f6f0d7b5a11"
	const riskID = "9a1c0e6a-52a4-4a0e-8d5e-1c2b3a4d5e6f"

	add := func(data *initiativeRiskStub, body string) int {
		s := &Service{Logger: otelzap.New(zap.NewNop()), InitiativeDataSvc: data}
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		r.SetPathValue("teamId", teamID)
		r.SetPathValue("initiativeId", initiativeID)
		w := httptest.NewRecorder()
		s.handleInitiativeRiskAdd("teamId")(w, r)

		return w.Code
	}

	data := &initiativeRiskStub{}
	assert.Equal(t, http.StatusOK, add(data, `{"riskId":"`+riskID+`"}`))
	assert.Equal(t, []string{initiativeID, riskID}, data.linked)
	assert.Equal(t, http.StatusBadRequest, add(&initiativeRiskStub{}, `{"riskId":"billing"}`))
	assert.Equal(t, http.StatusBadRequest,
		add(&initiativeRiskStub{err: thunderdome.ErrRiskLinkInvalid}, `{"riskId":"`+riskID+`"}`))
}
