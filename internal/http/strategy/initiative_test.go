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

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type initiativeCalls struct {
	err    error
	scope  thunderdome.InitiativeScope
	filter thunderdome.InitiativeFilter
	input  thunderdome.InitiativeInput
	viewer thunderdome.ItemViewer
	ids    []string
	text   string
	from   string
	to     string
}

// a fake for each role, so a handler reaching for another role's data has none
type (
	initiativesFake      struct{ *initiativeCalls }
	initiativeWritesFake struct{ *initiativeCalls }
	initiativeItemsFake  struct{ *initiativeCalls }
	initiativeTeamsFake  struct{ *initiativeCalls }
)

func (s initiativesFake) ListInitiatives(_ context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, filter thunderdome.InitiativeFilter,
) ([]*thunderdome.Initiative, error) {
	s.scope, s.viewer, s.filter = scope, viewer, filter
	return []*thunderdome.Initiative{}, s.err
}

func (s initiativesFake) ListItemInitiatives(_ context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.Initiative, error) {
	s.viewer, s.ids = viewer, []string{projectID, itemID}
	return []*thunderdome.Initiative{}, s.err
}

func (s initiativesFake) GetInitiative(_ context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, initiativeID string,
) (*thunderdome.InitiativeDetail, error) {
	s.scope, s.viewer, s.ids = scope, viewer, []string{initiativeID}
	return &thunderdome.InitiativeDetail{}, s.err
}

func (s initiativeWritesFake) CreateInitiative(_ context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, input thunderdome.InitiativeInput,
) (*thunderdome.Initiative, error) {
	s.scope, s.viewer, s.input = scope, viewer, input
	return &thunderdome.Initiative{}, s.err
}

func (s initiativeWritesFake) UpdateInitiative(_ context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, _ string, input thunderdome.InitiativeInput,
) (*thunderdome.Initiative, error) {
	s.scope, s.viewer, s.input = scope, viewer, input
	return &thunderdome.Initiative{}, s.err
}

func (s initiativeWritesFake) DeleteInitiative(_ context.Context, scope thunderdome.InitiativeScope, _ string) error {
	s.scope = scope
	return s.err
}

func (s initiativeItemsFake) ListInitiativeCandidates(_ context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, _ string, text string,
) ([]thunderdome.InitiativeItem, error) {
	s.scope, s.viewer, s.text = scope, viewer, text
	return []thunderdome.InitiativeItem{}, s.err
}

func (s initiativeItemsFake) AddInitiativeItem(_ context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, _ string, itemID string, teamID string,
) error {
	s.scope, s.viewer, s.ids = scope, viewer, []string{itemID, teamID}
	return s.err
}

func (s initiativeItemsFake) PlaceInitiativeItem(_ context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, _ string, itemID string, teamID string,
) error {
	s.scope, s.viewer, s.ids = scope, viewer, []string{itemID, teamID}
	return s.err
}

func (s initiativeItemsFake) RemoveInitiativeItem(_ context.Context, scope thunderdome.InitiativeScope, _ string,
	itemID string,
) error {
	s.scope, s.ids = scope, []string{itemID}
	return s.err
}

func (s initiativeTeamsFake) PlaceInitiativeTeam(_ context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, _ string, teamID string,
) error {
	s.scope, s.viewer, s.ids = scope, viewer, []string{teamID}
	return s.err
}

func (s initiativeTeamsFake) RemoveInitiativeTeam(_ context.Context, scope thunderdome.InitiativeScope, _ string,
	teamID string,
) error {
	s.scope, s.ids = scope, []string{teamID}
	return s.err
}

func (s initiativesFake) GetInitiativePlan(_ context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, from string, to string,
) (*thunderdome.InitiativePlan, error) {
	s.scope, s.viewer, s.from, s.to = scope, viewer, from, to
	return &thunderdome.InitiativePlan{}, s.err
}

func TestInitiativeHandlers(t *testing.T) {

	const dates = `"startDate":"2027-01-01","endDate":"2027-03-31"`

	tests := []struct {
		name     string
		handler  func(*Service, string) http.HandlerFunc
		pathName string
		url      string
		body     string
		userType string
		noOwner  bool
		err      error
		status   int
		check    func(*testing.T, *initiativeCalls)
	}{
		{name: "lists a team's initiatives", handler: (*Service).handleGetInitiatives, pathName: "teamId",
			status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Equal(t, thunderdome.InitiativeScope{TeamID: scopeProjectID}, s.scope)
			}},
		{name: "lists a department's initiatives", handler: (*Service).handleGetInitiatives, pathName: "departmentId",
			status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Equal(t, thunderdome.InitiativeScope{DepartmentID: scopeProjectID}, s.scope)
			}},
		{name: "lists an organization's initiatives for the viewer", handler: (*Service).handleGetInitiatives,
			pathName: "orgId", status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Equal(t, thunderdome.InitiativeScope{OrganizationID: scopeProjectID}, s.scope)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "global admins open everything", handler: (*Service).handleGetInitiatives, pathName: "orgId",
			userType: thunderdome.AdminUserType, status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) { assert.True(t, s.viewer.IsAdmin) }},
		{name: "owner must be an ID", handler: (*Service).handleGetInitiatives, pathName: "teamId", noOwner: true,
			status: http.StatusBadRequest},
		{name: "filters", handler: (*Service).handleGetInitiatives, pathName: "orgId",
			url:    "/?periodFrom=2027-01-01&periodTo=2027-03-31&ownerId=" + scopeLookupID + "&status=at_risk",
			status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Equal(t, thunderdome.InitiativeFilter{PeriodFrom: "2027-01-01", PeriodTo: "2027-03-31",
					OwnerID: scopeLookupID, Status: "at_risk"}, s.filter)
			}},
		{name: "a filter owner must be an ID", handler: (*Service).handleGetInitiatives, pathName: "orgId",
			url: "/?ownerId=x", status: http.StatusBadRequest},
		{name: "a filter period must be a date", handler: (*Service).handleGetInitiatives, pathName: "orgId",
			url: "/?periodFrom=soon", status: http.StatusBadRequest},
		{name: "a filter status is one of them", handler: (*Service).handleGetInitiatives, pathName: "orgId",
			url: "/?status=fine", status: http.StatusBadRequest},
		{name: "plans the period asked for", handler: (*Service).handleGetInitiativePlan, pathName: "orgId",
			url: "/?periodFrom=2027-01-01&periodTo=2027-03-31", status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Equal(t, "2027-01-01", s.from)
				assert.Equal(t, "2027-03-31", s.to)
			}},
		{name: "plans the current quarter by default", handler: (*Service).handleGetInitiativePlan,
			pathName: "teamId", status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Regexp(t, `^\d{4}-(01|04|07|10)-01$`, s.from)
				assert.Regexp(t, `^\d{4}-(03-31|06-30|09-30|12-31)$`, s.to)
			}},
		{name: "a plan period that is no good", handler: (*Service).handleGetInitiativePlan, pathName: "teamId",
			url: "/?periodFrom=2027-01-01", err: thunderdome.ErrInitiativeInvalid, status: http.StatusBadRequest},
		{name: "gets one", handler: (*Service).handleGetInitiative, pathName: "orgId", status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) { assert.Equal(t, []string{scopeLookupID}, s.ids) }},
		{name: "missing", handler: (*Service).handleGetInitiative, pathName: "orgId",
			err: thunderdome.ErrInitiativeNotFound, status: http.StatusNotFound},
		{name: "creates with tidied values", handler: (*Service).handleInitiativeCreate, pathName: "teamId",
			body:   `{"title":"  Move  ","ownerId":"` + scopeLookupID + `",` + dates + `}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Equal(t, thunderdome.InitiativeInput{Title: "Move", OwnerID: scopeLookupID,
					StartDate: "2027-01-01", EndDate: "2027-03-31", Status: "planned"}, s.input)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "needs a title", handler: (*Service).handleInitiativeCreate, pathName: "teamId",
			body: `{"title":" ",` + dates + `}`, status: http.StatusBadRequest},
		{name: "needs dates", handler: (*Service).handleInitiativeCreate, pathName: "teamId",
			body: `{"title":"a"}`, status: http.StatusBadRequest},
		{name: "dates are in order", handler: (*Service).handleInitiativeCreate, pathName: "teamId",
			body: `{"title":"a","startDate":"2027-03-31","endDate":"2027-01-01"}`, status: http.StatusBadRequest},
		{name: "the status is one of them", handler: (*Service).handleInitiativeCreate, pathName: "teamId",
			body: `{"title":"a","status":"fine",` + dates + `}`, status: http.StatusBadRequest},
		{name: "the owner must be an ID", handler: (*Service).handleInitiativeCreate, pathName: "teamId",
			body: `{"title":"a","ownerId":"x",` + dates + `}`, status: http.StatusBadRequest},
		{name: "an owner that can't be used", handler: (*Service).handleInitiativeUpdate, pathName: "teamId",
			body: `{"title":"a",` + dates + `}`, err: thunderdome.ErrInitiativeInvalid, status: http.StatusBadRequest},
		{name: "updates a missing one", handler: (*Service).handleInitiativeUpdate, pathName: "teamId",
			body: `{"title":"a",` + dates + `}`, err: thunderdome.ErrInitiativeNotFound, status: http.StatusNotFound},
		{name: "deletes", handler: (*Service).handleInitiativeDelete, pathName: "orgId", status: http.StatusOK},
		{name: "finds what to group", handler: (*Service).handleGetInitiativeCandidates, pathName: "orgId",
			url: "/?q=login", status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Equal(t, "login", s.text)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "groups work and places it", handler: (*Service).handleInitiativeItemAdd, pathName: "orgId",
			body: `{"id":"` + scopeLookupID + `","teamId":"` + scopeProjectID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Equal(t, []string{scopeLookupID, scopeProjectID}, s.ids)
			}},
		{name: "the work must be an ID", handler: (*Service).handleInitiativeItemAdd, pathName: "orgId",
			body: `{"id":"nope"}`, status: http.StatusBadRequest},
		{name: "the team must be an ID", handler: (*Service).handleInitiativeItemAdd, pathName: "orgId",
			body: `{"id":"` + scopeLookupID + `","teamId":"nope"}`, status: http.StatusBadRequest},
		{name: "work the person can't open", handler: (*Service).handleInitiativeItemAdd, pathName: "orgId",
			body: `{"id":"` + scopeLookupID + `"}`, err: thunderdome.ErrInitiativeItemInvalid,
			status: http.StatusBadRequest},
		{name: "groups as much as may be", handler: (*Service).handleInitiativeItemAdd, pathName: "orgId",
			body: `{"id":"` + scopeLookupID + `"}`, err: thunderdome.ErrInitiativeItemsFull, status: http.StatusConflict},
		{name: "moves work to a column", handler: (*Service).handleInitiativeItemPlace, pathName: "orgId",
			body: `{"teamId":"` + scopeProjectID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Equal(t, []string{scopeLookupID, scopeProjectID}, s.ids)
			}},
		{name: "moves work out of the columns", handler: (*Service).handleInitiativeItemPlace, pathName: "orgId",
			body: `{}`, status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) { assert.Equal(t, []string{scopeLookupID, ""}, s.ids) }},
		{name: "a column that is no team of the owner", handler: (*Service).handleInitiativeItemPlace,
			pathName: "orgId", body: `{"teamId":"` + scopeProjectID + `"}`, err: thunderdome.ErrInitiativeTeamInvalid,
			status: http.StatusBadRequest},
		{name: "removes work", handler: (*Service).handleInitiativeItemRemove, pathName: "orgId",
			status: http.StatusOK},
		{name: "work not grouped", handler: (*Service).handleInitiativeItemRemove, pathName: "orgId",
			err: thunderdome.ErrInitiativeNotFound, status: http.StatusNotFound},
		{name: "places in a column", handler: (*Service).handleInitiativeTeamPlace, pathName: "orgId",
			status: http.StatusOK,
			check:  func(t *testing.T, s *initiativeCalls) { assert.Equal(t, []string{scopeLookupID}, s.ids) }},
		{name: "lists the initiatives of a work item for the viewer",
			handler:  func(s *Service, _ string) http.HandlerFunc { return s.handleGetProjectItemInitiatives() },
			pathName: "projectId", status: http.StatusOK,
			check: func(t *testing.T, s *initiativeCalls) {
				assert.Equal(t, []string{scopeProjectID, scopeLookupID}, s.ids)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "the work item's project must be an ID",
			handler:  func(s *Service, _ string) http.HandlerFunc { return s.handleGetProjectItemInitiatives() },
			pathName: "projectId", noOwner: true, status: http.StatusBadRequest},
		{name: "takes out of a column", handler: (*Service).handleInitiativeTeamRemove, pathName: "orgId",
			status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := &initiativeCalls{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()),
				initiatives:      initiativesFake{calls},
				initiativeWrites: initiativeWritesFake{calls},
				initiativeItems:  initiativeItemsFake{calls},
				initiativeTeams:  initiativeTeamsFake{calls},
			}
			userType := tt.userType
			if userType == "" {
				userType = thunderdome.RegisteredUserType
			}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, userType)
			url := tt.url
			if url == "" {
				url = "/"
			}
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(tt.body))
			if !tt.noOwner {
				req.SetPathValue(tt.pathName, scopeProjectID)
			}
			req.SetPathValue("initiativeId", scopeLookupID)
			req.SetPathValue("itemId", scopeLookupID)
			req.SetPathValue("planTeamId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s, tt.pathName)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, calls)
			}
		})
	}
}
