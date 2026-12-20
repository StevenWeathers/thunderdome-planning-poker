package availabilityapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/availability"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type availabilityStub struct {
	AvailabilityDataSvc
	err        error
	owner      string
	set        thunderdome.Availability
	setFor     string
	timeOff    thunderdome.TimeOffInput
	timeOffFor string
	deleted    string
	scope      availability.Scope
	holiday    thunderdome.HolidayInput
	holidayID  string
}

func (a *availabilityStub) ListTeamAvailability(context.Context, string) ([]*thunderdome.TeamMemberAvailability, error) {
	return []*thunderdome.TeamMemberAvailability{}, a.err
}

func (a *availabilityStub) SetTeamMemberAvailability(_ context.Context, _ string, userID string,
	input thunderdome.Availability,
) error {
	a.setFor, a.set = userID, input
	return a.err
}

func (a *availabilityStub) ListTeamTimeOff(context.Context, string, string, string) ([]*thunderdome.TimeOff, error) {
	return []*thunderdome.TimeOff{}, a.err
}

func (a *availabilityStub) CreateTeamTimeOff(_ context.Context, _ string, userID string,
	input thunderdome.TimeOffInput,
) (string, error) {
	a.timeOffFor, a.timeOff = userID, input
	return "off-id", a.err
}

func (a *availabilityStub) TeamTimeOffUser(context.Context, string, string) (string, error) {
	return a.owner, a.err
}

func (a *availabilityStub) DeleteTeamTimeOff(_ context.Context, _ string, timeOffID string) error {
	a.deleted = timeOffID
	return a.err
}

func (a *availabilityStub) ListHolidays(_ context.Context, scope availability.Scope) ([]*thunderdome.Holiday, error) {
	a.scope = scope
	return []*thunderdome.Holiday{}, a.err
}

func (a *availabilityStub) CreateHoliday(_ context.Context, scope availability.Scope,
	input thunderdome.HolidayInput,
) (*thunderdome.Holiday, error) {
	a.scope, a.holiday = scope, input
	return &thunderdome.Holiday{ID: "h", Name: input.Name, Date: input.Date}, a.err
}

func (a *availabilityStub) DeleteHoliday(_ context.Context, scope availability.Scope, holidayID string) error {
	a.scope, a.holidayID = scope, holidayID
	return a.err
}

func TestAvailabilityHandlers(t *testing.T) {
	validate = validator.New()

	const (
		team    = "11111111-1111-1111-1111-111111111111"
		self    = "22222222-2222-2222-2222-222222222222"
		other   = "33333333-3333-3333-3333-333333333333"
		dept    = "44444444-4444-4444-4444-444444444444"
		org     = "55555555-5555-5555-5555-555555555555"
		itemID  = "66666666-6666-6666-6666-666666666666"
		memberR = "MEMBER"
		adminR  = thunderdome.AdminUserType
	)

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		path    map[string]string
		query   string
		body    string
		// teamRole is the requester's role in the team
		teamRole string
		err      error
		owner    string
		status   int
		check    func(*testing.T, *availabilityStub)
	}{
		{name: "gets team availability", handler: (*Service).handleGetTeamAvailability, status: http.StatusOK,
			path: map[string]string{"teamId": team}},
		{name: "sets own availability", handler: (*Service).handleTeamAvailabilitySet, teamRole: memberR,
			path: map[string]string{"teamId": team, "userId": self}, body: `{"workingDays":[3,1,2],"focusPercent":70}`,
			status: http.StatusOK, check: func(t *testing.T, a *availabilityStub) {
				assert.Equal(t, self, a.setFor)
				assert.Equal(t, []int{1, 2, 3}, a.set.WorkingDays)
				assert.Equal(t, 70, a.set.FocusPercent)
			}},
		{name: "a member can't set another's", handler: (*Service).handleTeamAvailabilitySet, teamRole: memberR,
			path: map[string]string{"teamId": team, "userId": other}, body: `{"workingDays":[1],"focusPercent":70}`,
			status: http.StatusForbidden, check: func(t *testing.T, a *availabilityStub) { assert.Empty(t, a.setFor) }},
		{name: "a team admin sets another's", handler: (*Service).handleTeamAvailabilitySet, teamRole: adminR,
			path: map[string]string{"teamId": team, "userId": other}, body: `{"workingDays":[1],"focusPercent":70}`,
			status: http.StatusOK, check: func(t *testing.T, a *availabilityStub) { assert.Equal(t, other, a.setFor) }},
		{name: "invalid availability", handler: (*Service).handleTeamAvailabilitySet, teamRole: memberR,
			path: map[string]string{"teamId": team, "userId": self}, body: `{"workingDays":[],"focusPercent":70}`,
			status: http.StatusBadRequest},
		{name: "not a team member", handler: (*Service).handleTeamAvailabilitySet, teamRole: adminR,
			path: map[string]string{"teamId": team, "userId": other}, body: `{"workingDays":[1],"focusPercent":70}`,
			err: thunderdome.ErrAvailabilityNotTeamMember, status: http.StatusNotFound},
		{name: "bad team id", handler: (*Service).handleGetTeamAvailability, status: http.StatusBadRequest,
			path: map[string]string{"teamId": "nope"}},

		{name: "lists time off", handler: (*Service).handleGetTeamTimeOff, status: http.StatusOK,
			path: map[string]string{"teamId": team}, query: "from=2027-01-01&to=2027-02-01"},
		{name: "bad time off range", handler: (*Service).handleGetTeamTimeOff, status: http.StatusBadRequest,
			path: map[string]string{"teamId": team}, query: "from=soon"},
		{name: "records own time off", handler: (*Service).handleTeamTimeOffCreate, teamRole: memberR,
			path: map[string]string{"teamId": team, "userId": self}, body: `{"startDate":"2027-01-05","endDate":"2027-01-08"}`,
			status: http.StatusOK, check: func(t *testing.T, a *availabilityStub) {
				assert.Equal(t, self, a.timeOffFor)
				assert.Equal(t, "2027-01-08", a.timeOff.End)
			}},
		{name: "a member can't record another's time off", handler: (*Service).handleTeamTimeOffCreate,
			teamRole: memberR, path: map[string]string{"teamId": team, "userId": other},
			body: `{"startDate":"2027-01-05","endDate":"2027-01-08"}`, status: http.StatusForbidden},
		{name: "time off ending before it starts", handler: (*Service).handleTeamTimeOffCreate, teamRole: memberR,
			path: map[string]string{"teamId": team, "userId": self}, body: `{"startDate":"2027-01-08","endDate":"2027-01-05"}`,
			status: http.StatusBadRequest},
		{name: "removes own time off", handler: (*Service).handleTeamTimeOffDelete, teamRole: memberR, owner: self,
			path: map[string]string{"teamId": team, "timeOffId": itemID}, status: http.StatusOK,
			check: func(t *testing.T, a *availabilityStub) { assert.Equal(t, itemID, a.deleted) }},
		{name: "a member can't remove another's", handler: (*Service).handleTeamTimeOffDelete, teamRole: memberR,
			owner: other, path: map[string]string{"teamId": team, "timeOffId": itemID}, status: http.StatusForbidden,
			check: func(t *testing.T, a *availabilityStub) { assert.Empty(t, a.deleted) }},
		{name: "a team admin removes another's", handler: (*Service).handleTeamTimeOffDelete, teamRole: adminR,
			owner: other, path: map[string]string{"teamId": team, "timeOffId": itemID}, status: http.StatusOK},
		{name: "time off not found", handler: (*Service).handleTeamTimeOffDelete, teamRole: memberR,
			err: thunderdome.ErrTimeOffNotFound, path: map[string]string{"teamId": team, "timeOffId": itemID},
			status: http.StatusNotFound},

		{name: "lists team holidays", handler: (*Service).handleGetTeamHolidays, status: http.StatusOK,
			path: map[string]string{"teamId": team}, check: func(t *testing.T, a *availabilityStub) {
				assert.Equal(t, availability.Scope{TeamID: team}, a.scope)
			}},
		{name: "adds a team holiday", handler: (*Service).handleTeamHolidayCreate, status: http.StatusOK,
			path: map[string]string{"teamId": team}, body: `{"name":" Founders Day ","date":"2027-03-01"}`,
			check: func(t *testing.T, a *availabilityStub) {
				assert.Equal(t, availability.Scope{TeamID: team}, a.scope)
				assert.Equal(t, "Founders Day", a.holiday.Name)
			}},
		{name: "holiday without a name", handler: (*Service).handleTeamHolidayCreate, status: http.StatusBadRequest,
			path: map[string]string{"teamId": team}, body: `{"name":" ","date":"2027-03-01"}`},
		{name: "holiday with a bad date", handler: (*Service).handleTeamHolidayCreate, status: http.StatusBadRequest,
			path: map[string]string{"teamId": team}, body: `{"name":"Day","date":"March"}`},
		{name: "removes a team holiday", handler: (*Service).handleTeamHolidayDelete, status: http.StatusOK,
			path: map[string]string{"teamId": team, "holidayId": itemID}, check: func(t *testing.T, a *availabilityStub) {
				assert.Equal(t, itemID, a.holidayID)
			}},
		{name: "holiday not found", handler: (*Service).handleTeamHolidayDelete, status: http.StatusNotFound,
			err: thunderdome.ErrHolidayNotFound, path: map[string]string{"teamId": team, "holidayId": itemID}},
		{name: "adds a department holiday", handler: (*Service).handleDepartmentHolidayCreate, status: http.StatusOK,
			path: map[string]string{"orgId": org, "departmentId": dept}, body: `{"name":"Day","date":"2027-03-01"}`,
			check: func(t *testing.T, a *availabilityStub) {
				assert.Equal(t, availability.Scope{DepartmentID: dept}, a.scope)
			}},
		{name: "lists organization holidays", handler: (*Service).handleGetOrganizationHolidays,
			status: http.StatusOK, path: map[string]string{"orgId": org}, check: func(t *testing.T, a *availabilityStub) {
				assert.Equal(t, availability.Scope{OrganizationID: org}, a.scope)
			}},
		{name: "removes an organization holiday", handler: (*Service).handleOrganizationHolidayDelete,
			status: http.StatusOK, path: map[string]string{"orgId": org, "holidayId": itemID},
			check: func(t *testing.T, a *availabilityStub) {
				assert.Equal(t, availability.Scope{OrganizationID: org}, a.scope)
			}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &availabilityStub{err: tt.err, owner: tt.owner}
			svc := &Service{AvailabilityDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPost, "/?"+tt.query, strings.NewReader(tt.body))
			for name, value := range tt.path {
				req.SetPathValue(name, value)
			}
			role := tt.teamRole
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, self)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			ctx = context.WithValue(ctx, web.ContextKeyUserTeamRoles, &thunderdome.UserTeamRoleInfo{TeamRole: &role})
			w := httptest.NewRecorder()

			tt.handler(svc)(w, req.WithContext(ctx))

			assert.Equal(t, tt.status, w.Code, w.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}
