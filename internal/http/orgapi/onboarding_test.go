package orgapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	onboardingTeamID = "0f8fad5b-d9cb-469f-a165-70867728950e"
	onboardingID     = "1f8fad5b-d9cb-469f-a165-70867728950e"
	onboardingStepID = "2f8fad5b-d9cb-469f-a165-70867728950e"
	onboardingMember = "3f8fad5b-d9cb-469f-a165-70867728950e"
	onboardingBuddy  = "4f8fad5b-d9cb-469f-a165-70867728950e"
	onboardingOther  = "5f8fad5b-d9cb-469f-a165-70867728950e"
)

type onboardingStub struct {
	OnboardingDataSvc
	err       error
	owner     *thunderdome.OnboardingOwner
	template  *thunderdome.OnboardingTemplateInput
	start     *thunderdome.OnboardingStartInput
	forTeam   bool
	listAll   bool
	stepSet   bool
	stepDone  bool
	deleted   bool
	buddy     string
	startedBy string
}

func (s *onboardingStub) OnboardingTemplateList(_ context.Context, owner thunderdome.OnboardingOwner,
) ([]*thunderdome.OnboardingTemplate, error) {
	s.owner = &owner
	return make([]*thunderdome.OnboardingTemplate, 0), s.err
}

func (s *onboardingStub) OnboardingTemplatesForTeam(context.Context, string) ([]*thunderdome.OnboardingTemplate, error) {
	s.forTeam = true
	return make([]*thunderdome.OnboardingTemplate, 0), s.err
}

func (s *onboardingStub) OnboardingTemplateCreate(_ context.Context, owner thunderdome.OnboardingOwner,
	in thunderdome.OnboardingTemplateInput,
) (*thunderdome.OnboardingTemplate, error) {
	s.owner, s.template = &owner, &in
	return &thunderdome.OnboardingTemplate{Name: in.Name}, s.err
}

func (s *onboardingStub) OnboardingTemplateUpdate(_ context.Context, owner thunderdome.OnboardingOwner, _ string,
	in thunderdome.OnboardingTemplateInput,
) (*thunderdome.OnboardingTemplate, error) {
	s.owner, s.template = &owner, &in
	return &thunderdome.OnboardingTemplate{Name: in.Name}, s.err
}

func (s *onboardingStub) OnboardingTemplateDelete(_ context.Context, owner thunderdome.OnboardingOwner, _ string) error {
	s.owner = &owner
	return s.err
}

func (s *onboardingStub) OnboardingList(_ context.Context, _ string, _ string, all bool) ([]*thunderdome.Onboarding, error) {
	s.listAll = all
	return make([]*thunderdome.Onboarding, 0), s.err
}

func (s *onboardingStub) OnboardingGet(context.Context, string, string) (*thunderdome.Onboarding, error) {
	o := &thunderdome.Onboarding{ID: onboardingID, Member: &thunderdome.OnboardingPerson{ID: onboardingMember}}
	if s.buddy != "" {
		o.Buddy = &thunderdome.OnboardingPerson{ID: s.buddy}
	}
	return o, s.err
}

func (s *onboardingStub) OnboardingStart(_ context.Context, _ string, startedBy string,
	in thunderdome.OnboardingStartInput,
) (*thunderdome.Onboarding, error) {
	s.start, s.startedBy = &in, startedBy
	return &thunderdome.Onboarding{ID: onboardingID}, s.err
}

func (s *onboardingStub) OnboardingSetStep(_ context.Context, _ string, _ string, _ string, done bool, _ string,
) (*thunderdome.Onboarding, error) {
	s.stepSet, s.stepDone = true, done
	return &thunderdome.Onboarding{ID: onboardingID}, s.err
}

func (s *onboardingStub) OnboardingDelete(context.Context, string, string) error {
	s.deleted = true
	return s.err
}

type onboardingCallOpts struct {
	userID   string
	userType string
	teamRole string
	method   string
}

func onboardingCall(stub *onboardingStub, handler http.HandlerFunc, body string, paths map[string]string,
	opts onboardingCallOpts,
) *httptest.ResponseRecorder {
	validate = validator.New()
	if opts.method == "" {
		opts.method = http.MethodPost
	}
	if opts.userType == "" {
		opts.userType = thunderdome.RegisteredUserType
	}
	r := httptest.NewRequest(opts.method, "/", strings.NewReader(body))
	for name, value := range paths {
		r.SetPathValue(name, value)
	}
	ctx := context.WithValue(r.Context(), web.ContextKeyUserID, opts.userID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, opts.userType)
	role := opts.teamRole
	if role == "" {
		role = thunderdome.EntityMemberUserType
	}
	ctx = context.WithValue(ctx, web.ContextKeyUserTeamRoles, &thunderdome.UserTeamRoleInfo{TeamRole: &role})
	w := httptest.NewRecorder()
	handler(w, r.WithContext(ctx))

	return w
}

func onboardingService(stub *onboardingStub) *Service {
	return &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), OnboardingDataSvc: stub}
}

func TestHandleOnboardingTemplates(t *testing.T) {
	t.Run("a team lists the templates it can use", func(t *testing.T) {
		stub := &onboardingStub{}
		w := onboardingCall(stub, onboardingService(stub).handleGetOnboardingTemplates("teamId"), "",
			map[string]string{"teamId": onboardingTeamID}, onboardingCallOpts{})
		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, stub.forTeam)
	})

	t.Run("a department lists its own", func(t *testing.T) {
		stub := &onboardingStub{}
		w := onboardingCall(stub, onboardingService(stub).handleGetOnboardingTemplates("departmentId"), "",
			map[string]string{"departmentId": onboardingTeamID}, onboardingCallOpts{})
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, thunderdome.OnboardingOwner{DepartmentID: onboardingTeamID}, *stub.owner)
	})

	t.Run("creates a template for the owner of the path", func(t *testing.T) {
		stub := &onboardingStub{}
		w := onboardingCall(stub, onboardingService(stub).handleOnboardingTemplateCreate("orgId"),
			`{"name":" Day one ","autoStart":true,"steps":[{"text":" Read ","link":"/wiki","dueOffsetDays":3}]}`,
			map[string]string{"orgId": onboardingTeamID}, onboardingCallOpts{})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Equal(t, thunderdome.OnboardingOwner{OrganizationID: onboardingTeamID}, *stub.owner)
		assert.Equal(t, "Day one", stub.template.Name)
		assert.True(t, stub.template.AutoStart)
		require.Len(t, stub.template.Steps, 1)
		assert.Equal(t, "Read", stub.template.Steps[0].Text)
		assert.NotEmpty(t, stub.template.Steps[0].ID)
	})

	t.Run("refuses what isn't allowed", func(t *testing.T) {
		for name, body := range map[string]string{
			"no name":        `{"name":"","steps":[]}`,
			"not json":       `{`,
			"script link":    `{"name":"x","steps":[{"text":"a","link":"javascript:alert(1)"}]}`,
			"a step no text": `{"name":"x","steps":[{"text":""}]}`,
			"negative days":  `{"name":"x","steps":[{"text":"a","dueOffsetDays":-1}]}`,
		} {
			stub := &onboardingStub{}
			w := onboardingCall(stub, onboardingService(stub).handleOnboardingTemplateCreate("teamId"), body,
				map[string]string{"teamId": onboardingTeamID}, onboardingCallOpts{})
			assert.Equal(t, http.StatusBadRequest, w.Code, name)
			assert.Nil(t, stub.template, name)
		}
	})

	t.Run("refuses an owner that isn't an ID", func(t *testing.T) {
		stub := &onboardingStub{}
		w := onboardingCall(stub, onboardingService(stub).handleOnboardingTemplateDelete("teamId"), "",
			map[string]string{"teamId": "nope", "templateId": onboardingStepID}, onboardingCallOpts{})
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Nil(t, stub.owner)
	})

	t.Run("answers what the service did", func(t *testing.T) {
		for err, code := range map[error]int{
			thunderdome.ErrOnboardingNotFound:     http.StatusNotFound,
			thunderdome.ErrOnboardingLimitReached: http.StatusConflict,
			thunderdome.ErrOnboardingInvalid:      http.StatusBadRequest,
			errors.New("boom"):                    http.StatusInternalServerError,
		} {
			stub := &onboardingStub{err: err}
			w := onboardingCall(stub, onboardingService(stub).handleOnboardingTemplateUpdate("teamId"),
				`{"name":"x"}`, map[string]string{"teamId": onboardingTeamID, "templateId": onboardingStepID},
				onboardingCallOpts{method: http.MethodPut})
			assert.Equal(t, code, w.Code, err.Error())
		}
	})
}

func TestHandleOnboardingStart(t *testing.T) {
	body := `{"templateId":"` + onboardingStepID + `","userId":"` + onboardingMember + `","buddyId":"` + onboardingBuddy + `"}`
	paths := map[string]string{"teamId": onboardingTeamID}

	t.Run("starts a checklist and says who did", func(t *testing.T) {
		stub := &onboardingStub{}
		w := onboardingCall(stub, onboardingService(stub).handleOnboardingStart(), body, paths,
			onboardingCallOpts{userID: onboardingOther})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Equal(t, onboardingMember, stub.start.UserID)
		assert.Equal(t, onboardingBuddy, stub.start.BuddyID)
		assert.Equal(t, onboardingOther, stub.startedBy)
	})

	t.Run("refuses a body that names no member", func(t *testing.T) {
		stub := &onboardingStub{}
		w := onboardingCall(stub, onboardingService(stub).handleOnboardingStart(),
			`{"templateId":"`+onboardingStepID+`"}`, paths, onboardingCallOpts{})
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Nil(t, stub.start)
	})

	t.Run("a checklist already started is a conflict", func(t *testing.T) {
		stub := &onboardingStub{err: thunderdome.ErrOnboardingAlreadyStarted}
		w := onboardingCall(stub, onboardingService(stub).handleOnboardingStart(), body, paths, onboardingCallOpts{})
		assert.Equal(t, http.StatusConflict, w.Code)
	})
}

func TestHandleOnboardingStepDone(t *testing.T) {
	paths := map[string]string{"teamId": onboardingTeamID, "onboardingId": onboardingID, "stepId": onboardingStepID}

	tests := []struct {
		name   string
		opts   onboardingCallOpts
		buddy  string
		status int
	}{
		{"the member", onboardingCallOpts{userID: onboardingMember}, "", http.StatusOK},
		{"the buddy", onboardingCallOpts{userID: onboardingBuddy}, onboardingBuddy, http.StatusOK},
		{"a team admin", onboardingCallOpts{userID: onboardingOther, teamRole: thunderdome.AdminUserType}, "", http.StatusOK},
		{"an admin of the app", onboardingCallOpts{userID: onboardingOther, userType: thunderdome.AdminUserType}, "", http.StatusOK},
		{"another member", onboardingCallOpts{userID: onboardingOther}, onboardingBuddy, http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &onboardingStub{buddy: tt.buddy}
			tt.opts.method = http.MethodPut
			w := onboardingCall(stub, onboardingService(stub).handleOnboardingStepDone(), `{"done":true}`, paths, tt.opts)
			assert.Equal(t, tt.status, w.Code)
			assert.Equal(t, tt.status == http.StatusOK, stub.stepSet)
		})
	}

	t.Run("puts a step back", func(t *testing.T) {
		stub := &onboardingStub{}
		onboardingCall(stub, onboardingService(stub).handleOnboardingStepDone(), `{"done":false}`, paths,
			onboardingCallOpts{userID: onboardingMember, method: http.MethodPut})
		assert.True(t, stub.stepSet)
		assert.False(t, stub.stepDone)
	})
}

func TestHandleGetOnboardings(t *testing.T) {
	for name, tt := range map[string]struct {
		opts onboardingCallOpts
		all  bool
	}{
		"a member sees theirs":  {onboardingCallOpts{userID: onboardingMember}, false},
		"a team admin sees all": {onboardingCallOpts{userID: onboardingMember, teamRole: thunderdome.AdminUserType}, true},
		"an app admin sees all": {onboardingCallOpts{userID: onboardingMember, userType: thunderdome.AdminUserType}, true},
	} {
		t.Run(name, func(t *testing.T) {
			stub := &onboardingStub{}
			tt.opts.method = http.MethodGet
			w := onboardingCall(stub, onboardingService(stub).handleGetOnboardings(), "",
				map[string]string{"teamId": onboardingTeamID}, tt.opts)
			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, tt.all, stub.listAll)
		})
	}
}

func TestHandleOnboardingDelete(t *testing.T) {
	stub := &onboardingStub{}
	w := onboardingCall(stub, onboardingService(stub).handleOnboardingDelete(), "",
		map[string]string{"teamId": onboardingTeamID, "onboardingId": onboardingID},
		onboardingCallOpts{method: http.MethodDelete})
	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, stub.deleted)
}
