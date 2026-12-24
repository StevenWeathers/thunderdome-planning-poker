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
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const moveTargetID = "77777777-7777-4777-8777-777777777777"

type moveStub struct {
	WorkItemDataSvc
	err         error
	called      bool
	target      string
	allowCreate bool
	mapping     thunderdome.ItemMoveMapping
}

func (s *moveStub) PreviewItemMove(_ context.Context, _ string, _ string, target string) (*thunderdome.ItemMovePreview, error) {
	s.called, s.target = true, target
	return &thunderdome.ItemMovePreview{}, s.err
}

func (s *moveStub) MoveItemToProject(_ context.Context, _ string, _ string, _ string, target string,
	mapping thunderdome.ItemMoveMapping, allowCreate bool,
) (*thunderdome.Item, error) {
	s.called, s.target, s.mapping, s.allowCreate = true, target, mapping, allowCreate
	return &thunderdome.Item{ID: scopeItemID}, s.err
}

type moveProjectStub struct {
	ProjectDataSvc
	role string
}

func (s moveProjectStub) IsUserProjectMember(_ context.Context, _ string, projectID string) (bool, string, error) {
	if projectID == moveTargetID && s.role == "" {
		return false, "", nil
	}
	return true, s.role, nil
}

type moveSubscriptionStub struct {
	access.Subscriptions
	paid map[string]bool
}

func (s moveSubscriptionStub) ProjectIsSubscribed(_ context.Context, projectID string) (bool, error) {
	return s.paid[projectID], nil
}

func TestHandleProjectItemMoveToProject(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		targetRole    string
		subscriptions bool
		paid          map[string]bool
		err           error
		status        int
		called        bool
	}{
		{"moves to a project the person works in", `{"targetProjectId":"` + moveTargetID + `"}`, "MEMBER", false, nil, nil, http.StatusOK, true},
		{"not a member of the target", `{"targetProjectId":"` + moveTargetID + `"}`, "", false, nil, nil, http.StatusForbidden, false},
		{"only a viewer of the target", `{"targetProjectId":"` + moveTargetID + `"}`, thunderdome.EntityViewerUserType, false, nil, nil, http.StatusForbidden, false},
		{"the same project", `{"targetProjectId":"` + scopeProjectID + `"}`, "MEMBER", false, nil, nil, http.StatusBadRequest, false},
		{"not a project ID", `{"targetProjectId":"nope"}`, "MEMBER", false, nil, nil, http.StatusBadRequest, false},
		{"no subscription", `{"targetProjectId":"` + moveTargetID + `"}`, "MEMBER", true, nil, nil, http.StatusForbidden, false},
		{"the source is subscribed", `{"targetProjectId":"` + moveTargetID + `"}`, "MEMBER", true, map[string]bool{scopeProjectID: true}, nil, http.StatusOK, true},
		{"the target is subscribed", `{"targetProjectId":"` + moveTargetID + `"}`, "MEMBER", true, map[string]bool{moveTargetID: true}, nil, http.StatusOK, true},
		{"nothing to match", `{"targetProjectId":"` + moveTargetID + `"}`, "MEMBER", false, nil, thunderdome.ErrItemMoveMappingRequired, http.StatusBadRequest, true},
		{"no such item", `{"targetProjectId":"` + moveTargetID + `"}`, "MEMBER", false, nil, thunderdome.ErrItemNotFound, http.StatusNotFound, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &moveStub{err: tt.err}
			s := &Service{
				SubscriptionsEnabled: tt.subscriptions,
				Logger:               otelzap.New(zap.NewNop()),
				WorkItemDataSvc:      stub,
				ProjectDataSvc:       moveProjectStub{role: tt.targetRole},
				OrganizationDataSvc:  moveOrgStub{},
				Guard: &access.Guard{
					Options:       access.Options{SubscriptionsEnabled: tt.subscriptions},
					Subscriptions: moveSubscriptionStub{paid: tt.paid},
				},
			}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			req := httptest.NewRequestWithContext(ctx, http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("itemId", scopeItemID)
			rec := httptest.NewRecorder()

			s.handleProjectItemMoveToProject()(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.called, stub.called)
			if tt.called {
				assert.Equal(t, moveTargetID, stub.target)
				assert.False(t, stub.allowCreate, "only those who manage the target's owner may copy entries into it")
			}
		})
	}
}

func TestHandleGetProjectItemMovePreview(t *testing.T) {
	stub := &moveStub{}
	s := &Service{
		Guard:  &access.Guard{},
		Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub,
		ProjectDataSvc: moveProjectStub{role: "MEMBER"}, OrganizationDataSvc: moveOrgStub{},
	}
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/?targetProjectId="+moveTargetID, nil)
	req.SetPathValue("projectId", scopeProjectID)
	req.SetPathValue("itemId", scopeItemID)
	rec := httptest.NewRecorder()

	s.handleGetProjectItemMovePreview()(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, moveTargetID, stub.target)
}

type moveOrgStub struct{ OrganizationDataSvc }

func (moveOrgStub) OrganizationUserRole(context.Context, string, string) (string, error) {
	return "MEMBER", nil
}

func (moveProjectStub) GetProjectByID(_ context.Context, projectID string) (*thunderdome.Project, error) {
	org := "88888888-8888-4888-8888-888888888888"
	return &thunderdome.Project{ID: projectID, OrganizationID: &org}, nil
}

func (s moveProjectStub) IsProjectArchived(context.Context, string) (bool, error) { return false, nil }

func (s *moveStub) CloneItemToProject(_ context.Context, _ string, _ string, _ string, _ string, target string,
	mapping thunderdome.ItemMoveMapping, allowCreate bool,
) (*thunderdome.Item, error) {
	s.called, s.target, s.mapping, s.allowCreate = true, target, mapping, allowCreate
	return &thunderdome.Item{ID: scopeItemID}, s.err
}

func TestHandleProjectItemCloneToProject(t *testing.T) {
	body := `{"targetProjectId":"` + moveTargetID + `"}`
	tests := []struct {
		name          string
		targetRole    string
		subscriptions bool
		paid          map[string]bool
		status        int
		called        bool
	}{
		{"clones to a project the person works in", "MEMBER", false, nil, http.StatusOK, true},
		{"only a viewer of the target", thunderdome.EntityViewerUserType, false, nil, http.StatusForbidden, false},
		{"not a member of the target", "", false, nil, http.StatusForbidden, false},
		{"paid as moving is", "MEMBER", true, nil, http.StatusForbidden, false},
		{"the target is subscribed", "MEMBER", true, map[string]bool{moveTargetID: true}, http.StatusOK, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &moveStub{}
			s := &Service{
				SubscriptionsEnabled: tt.subscriptions,
				Logger:               otelzap.New(zap.NewNop()),
				WorkItemDataSvc:      stub,
				ProjectDataSvc:       moveProjectStub{role: tt.targetRole},
				OrganizationDataSvc:  moveOrgStub{},
				Guard: &access.Guard{
					Options:       access.Options{SubscriptionsEnabled: tt.subscriptions},
					Subscriptions: moveSubscriptionStub{paid: tt.paid},
				},
			}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("itemId", scopeItemID)
			rec := httptest.NewRecorder()

			s.handleProjectItemClone()(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.called, stub.called)
		})
	}
}
