package riskapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type featureStub struct {
	RiskDataSvc
	watching *bool
	label    thunderdome.RiskLabelInput
	rows     []thunderdome.RiskImportRow
	filter   thunderdome.RiskFilter
	userID   string
	projects bool
	err      error
	linked   string
}

func (s *featureStub) LinkRiskInitiative(_ context.Context, _ thunderdome.RiskScope, _ thunderdome.RiskActor, _ string,
	initiativeID string) error {
	s.linked = initiativeID

	return s.err
}

func (s *featureStub) ListRiskRatings(context.Context, thunderdome.RiskScope, thunderdome.RiskActor,
	string) ([]*thunderdome.RiskRating, error) {
	return []*thunderdome.RiskRating{{Score: 12, UserName: "Freya"}}, s.err
}

func (s *featureStub) SetRiskWatch(_ context.Context, _ thunderdome.RiskScope, _ thunderdome.RiskActor, _ string,
	watching bool) error {
	s.watching = &watching

	return s.err
}

func (s *featureStub) CreateRiskLabel(_ context.Context, _ thunderdome.RiskScope, _ thunderdome.RiskActor,
	input thunderdome.RiskLabelInput) (*thunderdome.RiskLabel, error) {
	s.label = input

	return &thunderdome.RiskLabel{}, s.err
}

func (s *featureStub) ImportRisks(_ context.Context, _ thunderdome.RiskScope, _ thunderdome.RiskActor,
	rows []thunderdome.RiskImportRow) (*thunderdome.RiskImportResult, error) {
	s.rows = rows

	return &thunderdome.RiskImportResult{Imported: len(rows)}, s.err
}

func (s *featureStub) ListRisks(_ context.Context, _ thunderdome.RiskScope, _ thunderdome.RiskActor,
	filter thunderdome.RiskFilter) (*thunderdome.RiskList, error) {
	s.filter = filter

	return &thunderdome.RiskList{Risks: []*thunderdome.Risk{{Title: "Outage"}}}, s.err
}

func (s *featureStub) ListRiskRegisters(_ context.Context, userID string, projects bool) (
	[]*thunderdome.RiskSource, error) {
	s.userID, s.projects = userID, projects

	return []*thunderdome.RiskSource{}, s.err
}

// onRisk serves a handler of one risk, as a team member
func onRisk(t *testing.T, h http.HandlerFunc, body string) *httptest.ResponseRecorder {
	return serve(t, func(w http.ResponseWriter, r *http.Request) {
		r.SetPathValue("riskId", riskID)
		h(w, r)
	}, "/risks", body, map[any]any{web.ContextKeyUserTeamRoles: &thunderdome.UserTeamRoleInfo{}})
}

func featureService(data *featureStub) *Service {
	return &Service{Logger: otelzap.New(zap.NewNop()), RiskDataSvc: data, projects: true}
}

func TestHandleWatch(t *testing.T) {
	for _, watching := range []bool{true, false} {
		data := &featureStub{}
		w := onRisk(t, featureService(data).handleWatch("teamId", watching), "")

		assert.Equal(t, http.StatusOK, w.Code)
		require.NotNil(t, data.watching)
		assert.Equal(t, watching, *data.watching)
	}
}

func TestHandleLabelCreate(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
	}{
		{"saved", `{"name":" Security ","color":"red"}`, nil, http.StatusOK},
		{"no name", `{"name":" "}`, nil, http.StatusBadRequest},
		{"unknown color", `{"name":"a","color":"plaid"}`, nil, http.StatusBadRequest},
		{"not an admin", `{"name":"a"}`, thunderdome.ErrRiskForbidden, http.StatusForbidden},
		{"named already", `{"name":"a"}`, thunderdome.ErrRiskLabelExists, http.StatusConflict},
		{"full", `{"name":"a"}`, thunderdome.ErrRiskLabelLimitReached, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &featureStub{err: tt.err}
			w := onRisk(t, featureService(data).handleLabelCreate("teamId"), tt.body)

			assert.Equal(t, tt.status, w.Code)
			if tt.status == http.StatusOK {
				assert.Equal(t, thunderdome.RiskLabelInput{Name: "Security", Color: "red"}, data.label)
			}
		})
	}
}

func TestHandleImport(t *testing.T) {
	data := &featureStub{}
	w := onRisk(t, featureService(data).handleImport("teamId"), "Title,Likelihood,Impact\nOutage,2,3\n")

	assert.Equal(t, http.StatusOK, w.Code)
	require.Len(t, data.rows, 1)
	assert.Equal(t, "Outage", data.rows[0].Title)

	w = onRisk(t, featureService(&featureStub{}).handleImport("teamId"), "Name\nOutage\n")
	assert.Equal(t, http.StatusBadRequest, w.Code)

	w = onRisk(t, featureService(&featureStub{err: thunderdome.ErrRiskForbidden}).handleImport("teamId"),
		"Title,Likelihood,Impact\nOutage,2,3\n")
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestHandleExport(t *testing.T) {
	data := &featureStub{}
	w := onRisk(t, featureService(data).handleExport("teamId"), "")

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "text/csv; charset=utf-8", w.Header().Get("Content-Type"))
	assert.Equal(t, `attachment; filename="risks.csv"`, w.Header().Get("Content-Disposition"))
	assert.Contains(t, w.Body.String(), "Outage")
	assert.Equal(t, thunderdome.RiskFilter{State: thunderdome.RiskStateAll, Projects: true}, data.filter,
		"closed risks are exported too")
}

func TestHandleRegisters(t *testing.T) {
	data := &featureStub{}
	w := onRisk(t, featureService(data).handleRegisters(), "")

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "me", data.userID)
	assert.True(t, data.projects)
}

func TestHandleHistory(t *testing.T) {
	w := onRisk(t, featureService(&featureStub{}).handleHistory("teamId"), "")
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"userName":"Freya"`)

	w = onRisk(t, featureService(&featureStub{err: thunderdome.ErrRiskNotFound}).handleHistory("teamId"), "")
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandleInitiativeLink(t *testing.T) {
	const initiativeID = "0b6fbb6e-4f5c-4ce4-8f2a-0f6f0d7b5a11"
	tests := map[string]struct {
		body   string
		err    error
		status int
	}{
		"links it":               {body: `{"initiativeId":"` + initiativeID + `"}`, status: http.StatusOK},
		"needs an initiative":    {body: `{"initiativeId":"billing"}`, status: http.StatusBadRequest},
		"one that can't be tied": {body: `{"initiativeId":"` + initiativeID + `"}`, err: thunderdome.ErrRiskLinkInvalid, status: http.StatusBadRequest},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			data := &featureStub{err: test.err}
			w := onRisk(t, featureService(data).handleInitiativeLink("teamId"), test.body)

			assert.Equal(t, test.status, w.Code)
			if test.status == http.StatusOK {
				assert.Equal(t, initiativeID, data.linked)
			}
		})
	}
}
