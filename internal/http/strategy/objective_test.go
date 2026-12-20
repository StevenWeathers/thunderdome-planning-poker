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

type objectiveCalls struct {
	err      error
	scope    thunderdome.ObjectiveScope
	filter   thunderdome.ObjectiveFilter
	input    thunderdome.ObjectiveInput
	keyInput thunderdome.KeyResultInput
	checkIn  thunderdome.ObjectiveCheckIn
	viewer   thunderdome.ItemViewer
	target   string
	text     string
	ids      []string
}

// a fake for each role, so a handler reaching for another role's data has none
type (
	objectivesFake      struct{ *objectiveCalls }
	objectiveWritesFake struct{ *objectiveCalls }
	keyResultsFake      struct{ *objectiveCalls }
	keyResultLinksFake  struct{ *objectiveCalls }
)

func (s objectivesFake) ListObjectives(_ context.Context, scope thunderdome.ObjectiveScope,
	viewer thunderdome.ItemViewer, filter thunderdome.ObjectiveFilter,
) ([]*thunderdome.Objective, error) {
	s.scope, s.viewer, s.filter = scope, viewer, filter
	return []*thunderdome.Objective{}, s.err
}

func (s objectivesFake) ListParentOptions(_ context.Context, scope thunderdome.ObjectiveScope,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.Objective, error) {
	s.scope, s.viewer = scope, viewer
	return []*thunderdome.Objective{}, s.err
}

func (s objectivesFake) GetObjective(_ context.Context, scope thunderdome.ObjectiveScope,
	viewer thunderdome.ItemViewer, objectiveID string,
) (*thunderdome.ObjectiveDetail, error) {
	s.scope, s.viewer, s.ids = scope, viewer, []string{objectiveID}
	return &thunderdome.ObjectiveDetail{}, s.err
}

func (s objectiveWritesFake) CreateObjective(_ context.Context, scope thunderdome.ObjectiveScope,
	viewer thunderdome.ItemViewer, input thunderdome.ObjectiveInput,
) (*thunderdome.Objective, error) {
	s.scope, s.viewer, s.input = scope, viewer, input
	return &thunderdome.Objective{}, s.err
}

func (s objectiveWritesFake) UpdateObjective(_ context.Context, scope thunderdome.ObjectiveScope,
	viewer thunderdome.ItemViewer, _ string, input thunderdome.ObjectiveInput,
) (*thunderdome.Objective, error) {
	s.scope, s.viewer, s.input = scope, viewer, input
	return &thunderdome.Objective{}, s.err
}

func (s objectiveWritesFake) DeleteObjective(_ context.Context, scope thunderdome.ObjectiveScope, _ string) error {
	s.scope = scope
	return s.err
}

func (s objectiveWritesFake) CheckIn(_ context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer,
	_ string, checkIn thunderdome.ObjectiveCheckIn,
) (*thunderdome.ObjectiveUpdate, error) {
	s.scope, s.viewer, s.checkIn = scope, viewer, checkIn
	return &thunderdome.ObjectiveUpdate{}, s.err
}

func (s keyResultsFake) AddKeyResult(_ context.Context, scope thunderdome.ObjectiveScope, _ string,
	input thunderdome.KeyResultInput,
) (*thunderdome.ObjectiveKeyResult, error) {
	s.scope, s.keyInput = scope, input
	return &thunderdome.ObjectiveKeyResult{}, s.err
}

func (s keyResultsFake) UpdateKeyResult(_ context.Context, scope thunderdome.ObjectiveScope, _ string, keyResultID string,
	input thunderdome.KeyResultInput,
) (*thunderdome.ObjectiveKeyResult, error) {
	s.scope, s.keyInput, s.target = scope, input, keyResultID
	return &thunderdome.ObjectiveKeyResult{}, s.err
}

func (s keyResultsFake) DeleteKeyResult(_ context.Context, scope thunderdome.ObjectiveScope, _ string,
	keyResultID string,
) error {
	s.scope, s.target = scope, keyResultID
	return s.err
}

func (s keyResultLinksFake) ListCandidates(_ context.Context, scope thunderdome.ObjectiveScope,
	viewer thunderdome.ItemViewer, _ string, keyResultID string, text string,
) ([]thunderdome.ObjectiveRelated, error) {
	s.scope, s.viewer, s.target, s.text = scope, viewer, keyResultID, text
	return []thunderdome.ObjectiveRelated{}, s.err
}

func (s keyResultLinksFake) AddRelated(_ context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer,
	_ string, _ string, targetID string,
) error {
	s.scope, s.viewer, s.target = scope, viewer, targetID
	return s.err
}

func (s keyResultLinksFake) RemoveRelated(_ context.Context, scope thunderdome.ObjectiveScope, _ string, _ string,
	targetID string,
) error {
	s.scope, s.target = scope, targetID
	return s.err
}

func (s objectivesFake) ListItemObjectives(_ context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.Objective, error) {
	s.viewer, s.ids = viewer, []string{projectID, itemID}
	return []*thunderdome.Objective{}, s.err
}

func TestObjectiveHandlers(t *testing.T) {

	const quarter = `"periodStart":"2027-01-01","periodEnd":"2027-03-31"`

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
		check    func(*testing.T, *objectiveCalls)
	}{
		{name: "lists a team's objectives", handler: (*Service).handleGetObjectives, pathName: "teamId",
			status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, thunderdome.ObjectiveScope{TeamID: scopeProjectID}, s.scope)
			}},
		{name: "lists a department's objectives", handler: (*Service).handleGetObjectives, pathName: "departmentId",
			status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, thunderdome.ObjectiveScope{DepartmentID: scopeProjectID}, s.scope)
			}},
		{name: "lists an organization's objectives for the viewer", handler: (*Service).handleGetObjectives,
			pathName: "orgId", status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, thunderdome.ObjectiveScope{OrganizationID: scopeProjectID}, s.scope)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "global admins open everything", handler: (*Service).handleGetObjectives, pathName: "orgId",
			userType: thunderdome.AdminUserType, status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) { assert.True(t, s.viewer.IsAdmin) }},
		{name: "owner must be an ID", handler: (*Service).handleGetObjectives, pathName: "teamId", noOwner: true,
			status: http.StatusBadRequest},
		{name: "filters", handler: (*Service).handleGetObjectives, pathName: "orgId",
			url: "/?periodFrom=2027-01-01&periodTo=2027-03-31&ownerId=" + scopeLookupID + "&teamIdFilter=" +
				scopeLookupID + "&status=at_risk",
			status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, thunderdome.ObjectiveFilter{PeriodFrom: "2027-01-01", PeriodTo: "2027-03-31",
					OwnerID: scopeLookupID, TeamID: scopeLookupID, Status: "at_risk"}, s.filter)
			}},
		{name: "a filter owner must be an ID", handler: (*Service).handleGetObjectives, pathName: "orgId",
			url: "/?ownerId=x", status: http.StatusBadRequest},
		{name: "a filter team must be an ID", handler: (*Service).handleGetObjectives, pathName: "orgId",
			url: "/?teamIdFilter=x", status: http.StatusBadRequest},
		{name: "a filter period must be a date", handler: (*Service).handleGetObjectives, pathName: "orgId",
			url: "/?periodFrom=soon", status: http.StatusBadRequest},
		{name: "a filter status is one of them", handler: (*Service).handleGetObjectives, pathName: "orgId",
			url: "/?status=fine", status: http.StatusBadRequest},
		{name: "lists what an objective may roll up to", handler: (*Service).handleGetObjectiveParents,
			pathName: "teamId", status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, thunderdome.ObjectiveScope{TeamID: scopeProjectID}, s.scope)
			}},
		{name: "gets one", handler: (*Service).handleGetObjective, pathName: "orgId", status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) { assert.Equal(t, []string{scopeLookupID}, s.ids) }},
		{name: "missing", handler: (*Service).handleGetObjective, pathName: "orgId",
			err: thunderdome.ErrObjectiveNotFound, status: http.StatusNotFound},
		{name: "creates with tidied values", handler: (*Service).handleObjectiveCreate, pathName: "teamId",
			body:   `{"title":"  Grow  ","ownerId":"` + scopeLookupID + `","parentId":"` + scopeLookupID + `",` + quarter + `}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, thunderdome.ObjectiveInput{Title: "Grow", OwnerID: scopeLookupID,
					ParentID: scopeLookupID, PeriodKind: "quarter", PeriodStart: "2027-01-01", PeriodEnd: "2027-03-31"},
					s.input)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "needs a title", handler: (*Service).handleObjectiveCreate, pathName: "teamId",
			body: `{"title":" ",` + quarter + `}`, status: http.StatusBadRequest},
		{name: "needs a period", handler: (*Service).handleObjectiveCreate, pathName: "teamId",
			body: `{"title":"a"}`, status: http.StatusBadRequest},
		{name: "a quarter must be one", handler: (*Service).handleObjectiveCreate, pathName: "teamId",
			body: `{"title":"a","periodStart":"2027-01-02","periodEnd":"2027-03-31"}`, status: http.StatusBadRequest},
		{name: "a custom period may be any", handler: (*Service).handleObjectiveCreate, pathName: "teamId",
			body:   `{"title":"a","periodKind":"custom","periodStart":"2027-01-02","periodEnd":"2027-02-14"}`,
			status: http.StatusOK},
		{name: "the period kind is one of them", handler: (*Service).handleObjectiveCreate, pathName: "teamId",
			body: `{"title":"a","periodKind":"decade",` + quarter + `}`, status: http.StatusBadRequest},
		{name: "the owner must be an ID", handler: (*Service).handleObjectiveCreate, pathName: "teamId",
			body: `{"title":"a","ownerId":"x",` + quarter + `}`, status: http.StatusBadRequest},
		{name: "the parent must be an ID", handler: (*Service).handleObjectiveCreate, pathName: "teamId",
			body: `{"title":"a","parentId":"x",` + quarter + `}`, status: http.StatusBadRequest},
		{name: "a parent that can't be used", handler: (*Service).handleObjectiveUpdate, pathName: "teamId",
			body: `{"title":"a",` + quarter + `}`, err: thunderdome.ErrObjectiveInvalid, status: http.StatusBadRequest},
		{name: "updates a missing one", handler: (*Service).handleObjectiveUpdate, pathName: "teamId",
			body: `{"title":"a",` + quarter + `}`, err: thunderdome.ErrObjectiveNotFound, status: http.StatusNotFound},
		{name: "deletes", handler: (*Service).handleObjectiveDelete, pathName: "orgId", status: http.StatusOK},
		{name: "checks in", handler: (*Service).handleObjectiveCheckIn, pathName: "orgId",
			body:   `{"status":"at_risk","note":"  slipping ","keyResults":[{"keyResultId":"` + scopeLookupID + `","value":12.5}]}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, thunderdome.ObjectiveCheckIn{Status: "at_risk", Note: "slipping",
					Values: []thunderdome.ObjectiveCheckInValue{{KeyResultID: scopeLookupID, Value: 12.5}}}, s.checkIn)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "a check-in needs a status", handler: (*Service).handleObjectiveCheckIn, pathName: "orgId",
			body: `{"note":"hi"}`, status: http.StatusBadRequest},
		{name: "a check-in status is one of them", handler: (*Service).handleObjectiveCheckIn, pathName: "orgId",
			body: `{"status":"fine"}`, status: http.StatusBadRequest},
		{name: "a check-in key result must be an ID", handler: (*Service).handleObjectiveCheckIn, pathName: "orgId",
			body: `{"status":"on_track","keyResults":[{"keyResultId":"x","value":1}]}`, status: http.StatusBadRequest},
		{name: "only the owner or an admin checks in", handler: (*Service).handleObjectiveCheckIn, pathName: "orgId",
			body: `{"status":"on_track"}`, err: thunderdome.ErrObjectiveForbidden, status: http.StatusForbidden},
		{name: "adds a key result", handler: (*Service).handleKeyResultCreate, pathName: "orgId",
			body:   `{"title":" Signups ","unit":" users ","startValue":10,"targetValue":50,"currentValue":20}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, thunderdome.KeyResultInput{Title: "Signups", Unit: "users", Source: "manual",
					StartValue: 10, TargetValue: 50, CurrentValue: 20}, s.keyInput)
			}},
		{name: "a computed key result is a percentage", handler: (*Service).handleKeyResultCreate, pathName: "orgId",
			body: `{"title":"Ship","unit":"tickets","source":"releases","targetValue":7}`, status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, thunderdome.KeyResultInput{Title: "Ship", Unit: "%", Source: "releases",
					TargetValue: 100}, s.keyInput)
			}},
		{name: "a key result needs a title", handler: (*Service).handleKeyResultCreate, pathName: "orgId",
			body: `{"title":" "}`, status: http.StatusBadRequest},
		{name: "a key result may be measured by initiatives", handler: (*Service).handleKeyResultCreate, pathName: "orgId",
			body: `{"title":"a","source":"initiatives"}`, status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) { assert.Equal(t, "initiatives", s.keyInput.Source) }},
		{name: "a key result source is one of them", handler: (*Service).handleKeyResultCreate, pathName: "orgId",
			body: `{"title":"a","source":"guess"}`, status: http.StatusBadRequest},
		{name: "no more key results", handler: (*Service).handleKeyResultCreate, pathName: "orgId",
			body: `{"title":"a"}`, err: thunderdome.ErrObjectiveKeyResultsFull, status: http.StatusConflict},
		{name: "updates a key result", handler: (*Service).handleKeyResultUpdate, pathName: "orgId",
			body: `{"title":"a"}`, status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) { assert.Equal(t, scopeLookupID, s.target) }},
		{name: "updates a missing key result", handler: (*Service).handleKeyResultUpdate, pathName: "orgId",
			body: `{"title":"a"}`, err: thunderdome.ErrObjectiveNotFound, status: http.StatusNotFound},
		{name: "deletes a key result", handler: (*Service).handleKeyResultDelete, pathName: "orgId",
			status: http.StatusOK},
		{name: "finds what to count", handler: (*Service).handleGetKeyResultCandidates, pathName: "orgId",
			url: "/?q=login", status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, "login", s.text)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "counts", handler: (*Service).handleKeyResultRelatedAdd, pathName: "orgId",
			body: `{"id":"` + scopeLookupID + `"}`, status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) { assert.Equal(t, scopeLookupID, s.target) }},
		{name: "what is counted must be an ID", handler: (*Service).handleKeyResultRelatedAdd, pathName: "orgId",
			body: `{"id":"nope"}`, status: http.StatusBadRequest},
		{name: "not one the person can open", handler: (*Service).handleKeyResultRelatedAdd, pathName: "orgId",
			body: `{"id":"` + scopeLookupID + `"}`, err: thunderdome.ErrObjectiveRelatedInvalid,
			status: http.StatusBadRequest},
		{name: "counts as much as may be", handler: (*Service).handleKeyResultRelatedAdd, pathName: "orgId",
			body: `{"id":"` + scopeLookupID + `"}`, err: thunderdome.ErrObjectiveRelatedFull,
			status: http.StatusConflict},
		{name: "stops counting", handler: (*Service).handleKeyResultRelatedRemove, pathName: "orgId",
			status: http.StatusOK},
		{name: "not counted", handler: (*Service).handleKeyResultRelatedRemove, pathName: "orgId",
			err: thunderdome.ErrObjectiveNotFound, status: http.StatusNotFound},
		{name: "lists the objectives of a work item for the viewer",
			handler:  func(s *Service, _ string) http.HandlerFunc { return s.handleGetProjectItemObjectives() },
			pathName: "projectId", status: http.StatusOK,
			check: func(t *testing.T, s *objectiveCalls) {
				assert.Equal(t, []string{scopeProjectID, scopeLookupID}, s.ids)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := &objectiveCalls{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()),
				objectives:      objectivesFake{calls},
				objectiveWrites: objectiveWritesFake{calls},
				keyResults:      keyResultsFake{calls},
				keyResultLinks:  keyResultLinksFake{calls},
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
			req.SetPathValue("objectiveId", scopeLookupID)
			req.SetPathValue("keyResultId", scopeLookupID)
			req.SetPathValue("targetId", scopeLookupID)
			req.SetPathValue("itemId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s, tt.pathName)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, calls)
			}
		})
	}
}
