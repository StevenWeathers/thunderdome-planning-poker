package wikiapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type retroWikiTeamStub struct {
	TeamDataSvc
	roles thunderdome.UserTeamRoleInfo
	err   error
}

func (s *retroWikiTeamStub) TeamUserRolesByUserID(context.Context, string, string) (*thunderdome.UserTeamRoleInfo, error) {
	return &s.roles, s.err
}

func TestHandlePublishRetroWikiPage(t *testing.T) {
	const teamID = "55555555-5555-5555-5555-555555555555"
	member, viewer, admin := "MEMBER", thunderdome.EntityViewerUserType, thunderdome.AdminUserType
	onTeam := thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: &member}

	tests := []struct {
		name     string
		userType string
		userID   string
		retro    func(*thunderdome.Retro)
		team     retroWikiTeamStub
		code     int
	}{
		{"a facilitator on the team publishes", thunderdome.RegisteredUserType, ownerUserID, nil,
			retroWikiTeamStub{roles: onTeam}, http.StatusOK},
		{"an organization admin publishes", thunderdome.RegisteredUserType, ownerUserID, nil,
			retroWikiTeamStub{roles: thunderdome.UserTeamRoleInfo{AssociationLevel: "ORGANIZATION", OrganizationRole: &admin}},
			http.StatusOK},
		{"not someone who isn't facilitating", thunderdome.RegisteredUserType, childID, nil,
			retroWikiTeamStub{roles: onTeam}, http.StatusForbidden},
		{"not a facilitator who only views the team", thunderdome.RegisteredUserType, ownerUserID, nil,
			retroWikiTeamStub{roles: thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: &viewer}},
			http.StatusForbidden},
		{"not a facilitator from outside the team", thunderdome.RegisteredUserType, ownerUserID, nil,
			retroWikiTeamStub{err: errors.New("TEAM_NOT_FOUND")}, http.StatusForbidden},
		{"not before the retro is over", thunderdome.RegisteredUserType, ownerUserID,
			func(r *thunderdome.Retro) { r.Phase = "vote" }, retroWikiTeamStub{roles: onTeam}, http.StatusBadRequest},
		{"not a retro without a team", thunderdome.RegisteredUserType, ownerUserID,
			func(r *thunderdome.Retro) { r.TeamID = "" }, retroWikiTeamStub{roles: onTeam}, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			retro := completedRetro()
			retro.TeamID = teamID
			retro.Items[0].Content = "<script>alert(1)</script>\nand again"
			if tt.retro != nil {
				tt.retro(retro)
			}
			validate = validator.New()
			stub := &wikiStub{wikiID: "w1"}
			s := &Service{
				WikiDataSvc: stub, RetroDataSvc: &pageRetroStub{retro: retro}, TeamDataSvc: &tt.team,
				Logger: otelzap.New(zap.NewNop()),
			}
			req := httptest.NewRequest(http.MethodPost, "/",
				strings.NewReader(`{"title":"Sprint 4","actionItemsLabel":"Action Items"}`))
			req.SetPathValue("retroId", childID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, tt.userID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, tt.userType)
			rec := httptest.NewRecorder()
			s.handlePublishRetroWikiPage()(rec, req.WithContext(ctx))

			assert.Equal(t, tt.code, rec.Code)
			if tt.code != http.StatusOK {
				assert.Zero(t, stub.calls)
				return
			}
			assert.Equal(t, teamID, stub.scope.TeamID)
			assert.Equal(t, "Sprint 4", stub.input.Title)
			assert.Contains(t, stub.input.BodyHTML, "<h2>Needs work</h2>")
			assert.Contains(t, stub.input.BodyHTML,
				"<li>&lt;script&gt;alert(1)&lt;/script&gt;<br>and again [infra]</li>")
			assert.Contains(t, stub.input.BodyHTML, "<li>☑ Fix CI (Ana)</li>")
		})
	}
}

type retroAttachmentStub struct {
	list    *thunderdome.SessionAttachmentList
	session thunderdome.AttachmentSession
	viewer  thunderdome.AttachmentViewer
}

func (s *retroAttachmentStub) List(_ context.Context, session thunderdome.AttachmentSession,
	viewer thunderdome.AttachmentViewer,
) (*thunderdome.SessionAttachmentList, error) {
	s.session, s.viewer = session, viewer

	return s.list, nil
}

func TestPublishRetroWikiPageAttachments(t *testing.T) {
	const teamID = "55555555-5555-5555-5555-555555555555"
	member := "MEMBER"
	tests := []struct {
		name     string
		userType string
		list     *thunderdome.SessionAttachmentList
		viewerID string
		want     string
	}{
		{
			name: "those the publisher can open are linked", userType: thunderdome.RegisteredUserType,
			list: &thunderdome.SessionAttachmentList{Restricted: 2, Attachments: []*thunderdome.SessionAttachment{
				{ID: "a1", Title: "Flow <1>", Path: "/diagrams/d1"},
				// a page that only links to the retro
				{Title: "Linking", Path: "/team/t/wiki/p"},
			}},
			viewerID: ownerUserID,
			want:     `<h2>Linked</h2><ul><li><a href="/thunder/diagrams/d1">Flow &lt;1&gt;</a></li></ul>`,
		},
		{
			name: "nothing is added when there are none", userType: thunderdome.AdminUserType,
			list: &thunderdome.SessionAttachmentList{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			retro := completedRetro()
			retro.TeamID = teamID
			validate = validator.New()
			stub := &wikiStub{wikiID: "w1"}
			attachments := &retroAttachmentStub{list: tt.list}
			s := &Service{
				Config:      &Config{PathPrefix: "/thunder"},
				WikiDataSvc: stub, RetroDataSvc: &pageRetroStub{retro: retro},
				TeamDataSvc: &retroWikiTeamStub{roles: thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: &member}},
				Logger:      otelzap.New(zap.NewNop()),
				Attachments: attachments, AttachmentKinds: thunderdome.AttachmentKinds,
			}
			req := httptest.NewRequest(http.MethodPost, "/",
				strings.NewReader(`{"title":"Sprint 4","actionItemsLabel":"Action Items","attachmentsLabel":"Linked"}`))
			req.SetPathValue("retroId", childID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, tt.userType)
			rec := httptest.NewRecorder()
			s.handlePublishRetroWikiPage()(rec, req.WithContext(ctx))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tt.viewerID, attachments.viewer.UserID)
			assert.Equal(t, thunderdome.SessionTypeRetro, attachments.session.Type)
			if tt.want == "" {
				assert.NotContains(t, stub.input.BodyHTML, "Linked")
				return
			}
			assert.Contains(t, stub.input.BodyHTML, tt.want)
		})
	}
}
