package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type reviewCycleStub struct {
	ReviewCycleDataSvc
	err   error
	calls []any
}

func (s *reviewCycleStub) record(call ...any) error {
	s.calls = call
	return s.err
}

func (s *reviewCycleStub) ReviewCycles(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, _ string) ([]*thunderdome.ReviewCycle, error) {
	return []*thunderdome.ReviewCycle{}, s.record("list", kind, id)
}

func (s *reviewCycleStub) ReviewCycle(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, readerID string) (*thunderdome.ReviewCycleDetail, error) {
	return &thunderdome.ReviewCycleDetail{}, s.record("get", kind, id, cycleID)
}

func (s *reviewCycleStub) ReviewCycleCreate(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, userID string, settings thunderdome.ReviewCycleSettings, content thunderdome.ReviewTemplateContent, templateID string, version int) (string, error) {
	return childID, s.record("create", kind, settings.Name, content.Name, templateID, version)
}

func (s *reviewCycleStub) ReviewCycleDelete(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string) error {
	return s.record("delete", kind, cycleID)
}

func (s *reviewCycleStub) ReviewCycleAddPairings(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, keys []thunderdome.ReviewPairingKey) error {
	return s.record("add", kind, cycleID, actorID, len(keys))
}

func (s *reviewCycleStub) ReviewCycleRemovePairing(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, pairingID string) error {
	return s.record("remove", kind, cycleID, actorID, pairingID)
}

func (s *reviewCycleStub) ReviewCycleSetHRReviewers(_ context.Context, organizationID string, cycleID string, userIDs []string) error {
	return s.record("hr", organizationID, cycleID, userIDs)
}

func (s *reviewCycleStub) ReviewParticipations(_ context.Context, userID string) ([]*thunderdome.ReviewParticipation, error) {
	return []*thunderdome.ReviewParticipation{}, s.record("mine", userID)
}

func (s *reviewCycleStub) ReviewCycleSetClosed(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, closed bool) error {
	return s.record("closed", kind, cycleID, closed)
}

func (s *reviewCycleStub) ReviewCycleReassign(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, pairingID string, reviewerID string) error {
	return s.record("reassign", kind, cycleID, actorID, pairingID, reviewerID)
}

func (s *reviewCycleStub) Review(context.Context, string, string) (*thunderdome.ReviewForm, error) {
	return &thunderdome.ReviewForm{Questions: []*thunderdome.ReviewQuestion{
		{ID: "q", AnswerType: thunderdome.ReviewAnswerText, Required: true},
	}}, s.err
}

func (s *reviewCycleStub) ReviewSave(_ context.Context, userID string, pairingID string, answers thunderdome.ReviewAnswers, submit bool, revision int) (int, error) {
	return revision + 1, s.record("save", userID, pairingID, answers["q"].Text, submit, revision)
}

func (s *reviewCycleStub) ReviewPeers(_ context.Context, userID string, cycleID string) (*thunderdome.ReviewPeers, error) {
	return &thunderdome.ReviewPeers{}, s.record("peers", userID, cycleID)
}

func (s *reviewCycleStub) ReviewPeerName(_ context.Context, userID string, cycleID string, peerID string) error {
	return s.record("name", userID, cycleID, peerID)
}

func (s *reviewCycleStub) ReviewPeersApprove(_ context.Context, userID string, cycleID string, subjectID string, peerIDs []string) error {
	return s.record("approve", userID, subjectID, peerIDs)
}

func (s *reviewCycleStub) ReviewPeerWithdraw(_ context.Context, userID string, cycleID string, subjectID string, peerID string) error {
	return s.record("withdraw", userID, subjectID, peerID)
}

func (s *reviewCycleStub) ReviewResultsList(_ context.Context, userID string) ([]*thunderdome.ReviewResultCycle, error) {
	return []*thunderdome.ReviewResultCycle{}, s.record("results", userID)
}

func (s *reviewCycleStub) ReviewExport(_ context.Context, userID string) ([]*thunderdome.ReviewExport, error) {
	return []*thunderdome.ReviewExport{}, s.record("export", userID)
}

func (s *reviewCycleStub) ReviewRatings(_ context.Context, readerID string, cycleID string) (*thunderdome.ReviewRatings, error) {
	return &thunderdome.ReviewRatings{}, s.record("ratings", readerID, cycleID)
}

func (s *reviewCycleStub) ReviewResults(_ context.Context, readerID string, cycleID string, subjectID string) (*thunderdome.ReviewResults, error) {
	return &thunderdome.ReviewResults{}, s.record("read", readerID, cycleID, subjectID)
}

func (s *reviewCycleStub) ReviewShare(_ context.Context, userID string, cycleID string, subjectID string) error {
	return s.record("share", userID, cycleID, subjectID)
}

func (s *reviewCycleStub) ReviewAcknowledge(_ context.Context, userID string, cycleID string, response string) error {
	return s.record("acknowledge", userID, cycleID, response)
}

func (s *reviewCycleStub) ReviewCycleRelease(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string) error {
	return s.record("release", kind, cycleID)
}

func (s *reviewCycleStub) ReviewCycleReopen(_ context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, pairingID string) error {
	return s.record("reopen", kind, cycleID, actorID, pairingID)
}

func (s *reviewCycleStub) ProjectReviewParticipants(_ context.Context, projectID string) (int, error) {
	return 2, s.record("projectPeople", projectID)
}

func (s *reviewCycleStub) ProjectReviews(_ context.Context, projectID string, _ string) ([]*thunderdome.ReviewCycle, error) {
	return []*thunderdome.ReviewCycle{}, s.record("projectList", projectID)
}

func (s *reviewCycleStub) ProjectReview(_ context.Context, projectID string, cycleID string, _ string) (*thunderdome.ReviewCycleDetail, error) {
	return &thunderdome.ReviewCycleDetail{}, s.record("projectGet", projectID, cycleID)
}

func (s *reviewCycleStub) ProjectReviewCreate(_ context.Context, projectID string, _ string, settings thunderdome.ReviewCycleSettings, anonymous bool, content thunderdome.ReviewTemplateContent, _ string, _ int) (string, error) {
	return childID, s.record("projectCreate", projectID, settings.Name, anonymous, content.Name, settings.DueDates["peer"])
}

func (s *reviewCycleStub) ProjectReviewAddPairings(_ context.Context, projectID string, cycleID string, actorID string, keys []thunderdome.ReviewPairingKey) error {
	return s.record("projectAdd", projectID, cycleID, actorID, len(keys))
}

type projectReviewProjectStub struct {
	ProjectDataSvc
	role string
}

func (s projectReviewProjectStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return s.role != "", s.role, nil
}

func TestProjectReviewRoutes(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	path := "/api/projects/" + logoTeamID + "/reviews"
	one := path + "/" + childID
	start := `{"name":"Release 1","dueDate":"2027-02-01","anonymous":true,"starter":"sbi"}`

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		role   string
		status int
		calls  []any
	}{
		{name: "counts who would take part", method: "GET", path: "/api/projects/" + logoTeamID + "/review-participants", status: 200,
			calls: []any{"projectPeople", logoTeamID}},
		{name: "lists", method: "GET", path: path, status: 200, calls: []any{"projectList", logoTeamID}},
		{name: "members can't list", method: "GET", path: path, role: "MEMBER", status: 403},
		{name: "starts", method: "POST", path: path, body: start, status: 200,
			calls: []any{"projectCreate", logoTeamID, "Release 1", true, "SBI", "2027-02-01"}},
		{name: "a starter asking nothing of peers", method: "POST", path: path, status: 400,
			body: `{"name":"R","dueDate":"2027-02-01","starter":"self"}`},
		{name: "no due date", method: "POST", path: path, status: 400, body: `{"name":"R","starter":"sbi"}`},
		{name: "members can't start", method: "POST", path: path, body: start, role: "MEMBER", status: 403},
		{name: "gets", method: "GET", path: one, status: 200, calls: []any{"projectGet", logoTeamID, childID}},
		{name: "trims", method: "DELETE", path: one + "/pairings/" + childID, status: 200,
			calls: []any{"remove", thunderdome.ReviewScopeProject, childID, ownerUserID, childID}},
		{name: "puts back", method: "POST", path: one + "/pairings", status: 200,
			body:  `{"pairings":[{"type":"peer","reviewerId":"` + otherUserID + `","subjectId":"` + ownerUserID + `"}]}`,
			calls: []any{"projectAdd", logoTeamID, childID, ownerUserID, 1}},
		{name: "releases", method: "POST", path: one + "/release", status: 200,
			calls: []any{"release", thunderdome.ReviewScopeProject, childID}},
		{name: "members can't release", method: "POST", path: one + "/release", role: "MEMBER", status: 403},
		{name: "closes", method: "PUT", path: one + "/closed", status: 200,
			calls: []any{"closed", thunderdome.ReviewScopeProject, childID, true}},
		{name: "deletes", method: "DELETE", path: one, status: 200,
			calls: []any{"delete", thunderdome.ReviewScopeProject, childID}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &reviewCycleStub{}
			role := tt.role
			if role == "" {
				role = "ADMIN"
			}
			router := New(Service{
				Config: &Config{SubscriptionsEnabled: true, FeatureProject: true},
				Logger: otelzap.New(zap.NewNop()),
				Cookie: routeCookieStub{},
				AccountServices: AccountServices{
					AuthDataSvc:  avatarAuthStub{user: registered},
					AlertDataSvc: routeAlertStub{},
				},
				SessionServices: SessionServices{
					PokerDataSvc:      routePokerStub{},
					RetroDataSvc:      routeRetroStub{},
					StoryboardDataSvc: routeStoryboardStub{},
				},
				ProjectServices: ProjectServices{ProjectDataSvc: projectReviewProjectStub{role: role}},
				ReviewServices:  ReviewServices{ReviewCycleDataSvc: stub},
			}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.calls, stub.calls)
		})
	}
}

type cycleTemplateStub struct {
	ReviewTemplateDataSvc
}

func (cycleTemplateStub) ReviewTemplates(context.Context, thunderdome.ScopeFeatureKind, string) ([]*thunderdome.ReviewTemplate, error) {
	return []*thunderdome.ReviewTemplate{{ID: childID, Version: 3, ReviewTemplateContent: thunderdome.ReviewTemplateContent{
		Name: "Ours", ReviewTypes: []string{"self", "peer"},
		Questions: []*thunderdome.ReviewQuestion{{ReviewTypes: []string{"self"}}},
	}}}, nil
}

func TestReviewCycleRoutes(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	settings := `"name":"Q1","periodKind":"quarter","startDate":"2027-01-01","endDate":"2027-03-31"`
	starter := `{` + settings + `,"dueDates":{"self":"2027-04-09"},"starter":"sbi","locale":"en"}`
	saved := `{` + settings + `,"dueDates":{"self":"2027-04-09"},"templateId":"` + childID + `"}`
	orgPath := "/api/organizations/" + logoTeamID + "/review-cycles"
	teamPath := "/api/teams/" + logoTeamID + "/review-cycles"
	one := orgPath + "/" + childID
	admin := logoOrgStub{role: "ADMIN", subscribed: true}
	lapsed := logoOrgStub{role: "ADMIN"}
	member := logoOrgStub{role: "MEMBER"}
	const org, team = thunderdome.ScopeFeatureOrganization, thunderdome.ScopeFeatureTeam

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		org    logoOrgStub
		team   logoTeamStub
		err    error
		status int
		calls  []any
	}{
		{name: "starters", method: "GET", path: "/api/review-starters?locale=de", status: 200},
		{name: "a cycle's ratings", method: "GET", path: "/api/my-review-results/" + childID + "/ratings", status: 200,
			calls: []any{"ratings", ownerUserID, childID}},
		{name: "one's own export", method: "GET", path: "/api/my-review-results/export", status: 200,
			calls: []any{"export", ownerUserID}},
		{name: "one's own", method: "GET", path: "/api/my-review-cycles", status: 200, calls: []any{"mine", ownerUserID}},
		{name: "one's peers", method: "GET", path: "/api/my-review-cycles/" + childID + "/peers", status: 200,
			calls: []any{"peers", ownerUserID, childID}},
		{name: "names a peer", method: "PUT", path: "/api/my-review-cycles/" + childID + "/peers/" + otherUserID, status: 200,
			calls: []any{"name", ownerUserID, childID, otherUserID}},
		{name: "a peer at the cap", method: "PUT", path: "/api/my-review-cycles/" + childID + "/peers/" + otherUserID,
			err: thunderdome.ErrReviewPeerUnavailable, status: 400, calls: []any{"name", ownerUserID, childID, otherUserID}},
		{name: "withdraws only one's own", method: "DELETE", path: "/api/my-review-cycles/" + childID + "/peers/" + otherUserID, status: 200,
			calls: []any{"withdraw", ownerUserID, ownerUserID, otherUserID}},
		{name: "approves", method: "POST", path: "/api/my-review-cycles/" + childID + "/approvals/" + otherUserID, status: 200,
			body: `{"peerIds":["` + childID + `"]}`, calls: []any{"approve", ownerUserID, otherUserID, []string{childID}}},
		{name: "approves no one", method: "POST", path: "/api/my-review-cycles/" + childID + "/approvals/" + otherUserID, status: 400,
			body: `{"peerIds":[]}`},
		{name: "declines", method: "DELETE", path: "/api/my-review-cycles/" + childID + "/approvals/" + otherUserID + "/" + childID, status: 200,
			calls: []any{"withdraw", ownerUserID, otherUserID, childID}},
		{name: "not one's to approve", method: "DELETE", path: "/api/my-review-cycles/" + childID + "/approvals/" + otherUserID + "/" + childID,
			err: thunderdome.ErrReviewCycleNotFound, status: 404, calls: []any{"withdraw", ownerUserID, otherUserID, childID}},
		{name: "one's results", method: "GET", path: "/api/my-review-results", status: 200,
			calls: []any{"results", ownerUserID}},
		{name: "reads results", method: "GET", path: "/api/my-review-results/" + childID + "/" + otherUserID, status: 200,
			calls: []any{"read", ownerUserID, childID, otherUserID}},
		{name: "results one may not read", method: "GET", path: "/api/my-review-results/" + childID + "/" + otherUserID,
			err: thunderdome.ErrReviewNotFound, status: 404, calls: []any{"read", ownerUserID, childID, otherUserID}},
		{name: "shares", method: "POST", path: "/api/my-review-results/" + childID + "/" + otherUserID + "/share", status: 200,
			calls: []any{"share", ownerUserID, childID, otherUserID}},
		{name: "shares too early", method: "POST", path: "/api/my-review-results/" + childID + "/" + otherUserID + "/share",
			err: thunderdome.ErrReviewNotReleased, status: 400, calls: []any{"share", ownerUserID, childID, otherUserID}},
		{name: "acknowledges, keeping formatting only", method: "POST", path: "/api/my-review-results/" + childID + "/acknowledge", status: 200,
			body: `{"response":"<p onclick=\"x()\">Ok<img src=\"x\"></p>"}`, calls: []any{"acknowledge", ownerUserID, childID, "<p>Ok</p>"}},
		{name: "releases", method: "POST", path: one + "/release", org: admin, status: 200,
			calls: []any{"release", org, childID}},
		{name: "members can't release", method: "POST", path: one + "/release", org: member, status: 403},
		{name: "reopens", method: "PUT", path: one + "/pairings/" + childID + "/reopened", org: admin, status: 200,
			calls: []any{"reopen", org, childID, ownerUserID, childID}},
		{name: "members can't reopen", method: "PUT", path: one + "/pairings/" + childID + "/reopened", org: member,
			status: 403},
		{name: "gets a review", method: "GET", path: "/api/my-reviews/" + childID, status: 200},
		{name: "someone else's review", method: "GET", path: "/api/my-reviews/" + childID,
			err: thunderdome.ErrReviewNotFound, status: 404},
		{name: "a bad id", method: "GET", path: "/api/my-reviews/nope", status: 400},
		{name: "submits, keeping formatting only", method: "PUT", path: "/api/my-reviews/" + childID, status: 200,
			body:  `{"answers":{"q":{"text":"<p onclick=\"x()\">Hi<img src=\"x\"></p>"}},"submit":true,"revision":2}`,
			calls: []any{"save", ownerUserID, childID, "<p>Hi</p>", true, 2}},
		{name: "takes long answers", method: "PUT", path: "/api/my-reviews/" + childID, status: 200,
			body:  `{"answers":{"q":{"text":"` + strings.Repeat("я", 40000/3) + `"}},"revision":0}`,
			calls: []any{"save", ownerUserID, childID, strings.Repeat("я", 40000/3), false, 0}},
		{name: "a long body elsewhere", method: "POST", path: orgPath, org: admin, status: 413,
			body: strings.Repeat(" ", 70000)},
		{name: "submits nothing", method: "PUT", path: "/api/my-reviews/" + childID, status: 400,
			body: `{"answers":{},"submit":true}`},
		{name: "closes", method: "PUT", path: one + "/closed", org: admin, status: 200,
			calls: []any{"closed", org, childID, true}},
		{name: "opens", method: "DELETE", path: one + "/closed", org: admin, status: 200,
			calls: []any{"closed", org, childID, false}},
		{name: "members can't close", method: "PUT", path: one + "/closed", org: member, status: 403},
		{name: "reassigns", method: "PUT", path: one + "/pairings/" + childID + "/reviewer", org: admin, status: 200,
			body:  `{"reviewerId":"` + otherUserID + `"}`,
			calls: []any{"reassign", org, childID, ownerUserID, childID, otherUserID}},
		{name: "lists", method: "GET", path: orgPath, org: admin, status: 200, calls: []any{"list", org, logoTeamID}},
		{name: "members can't list", method: "GET", path: orgPath, org: member, status: 403},
		{name: "a team without an organization", method: "GET", path: teamPath,
			team: logoTeamStub{member: true, teamRole: "ADMIN"}, err: thunderdome.ErrReviewCycleNoOrganization,
			status: 400, calls: []any{"list", team, logoTeamID}},
		{name: "team member can't", method: "GET", path: teamPath, team: logoTeamStub{member: true, teamRole: "MEMBER"},
			status: 403},
		{name: "a starter is free", method: "POST", path: orgPath, body: starter, org: lapsed, status: 200,
			calls: []any{"create", org, "Q1", "SBI", "", 0}},
		{name: "a saved template", method: "POST", path: orgPath, body: saved, org: admin, status: 200,
			calls: []any{"create", org, "Q1", "Ours", childID, 3}},
		{name: "a saved template without a subscription", method: "POST", path: orgPath, body: saved, org: lapsed, status: 403},
		{name: "neither", method: "POST", path: orgPath, body: `{` + settings + `,"dueDates":{"self":"2027-04-09"}}`,
			org: admin, status: 400},
		{name: "nothing asked of peers", method: "POST", path: orgPath, org: admin, status: 400,
			body: `{` + settings + `,"dueDates":{"peer":"2027-04-09"},"templateId":"` + childID + `"}`},
		{name: "upward with another starter", method: "POST", path: orgPath, org: lapsed, status: 200,
			body:  `{` + settings + `,"dueDates":{"upward":"2027-04-09"},"starter":"sbi"}`,
			calls: []any{"create", org, "Q1", "SBI", "", 0}},
		{name: "a kind the starter isn't for", method: "POST", path: orgPath, org: admin, status: 400,
			body: `{` + settings + `,"dueDates":{"peer":"2027-04-09"},"starter":"upward"}`},
		{name: "no due dates", method: "POST", path: orgPath, org: admin, status: 400,
			body: `{` + settings + `,"starter":"sbi"}`},
		{name: "gets", method: "GET", path: one, org: admin, status: 200, calls: []any{"get", org, logoTeamID, childID}},
		{name: "deletes", method: "DELETE", path: one, org: admin, status: 200, calls: []any{"delete", org, childID}},
		{name: "adds pairings", method: "POST", path: one + "/pairings", org: admin, status: 200,
			body:  `{"pairings":[{"type":"self","reviewerId":"` + otherUserID + `","subjectId":"` + otherUserID + `"}]}`,
			calls: []any{"add", org, childID, ownerUserID, 1}},
		{name: "an unknown kind of review is not added", method: "POST", path: one + "/pairings", org: admin, status: 400,
			body: `{"pairings":[{"type":"crowd","reviewerId":"` + otherUserID + `","subjectId":"` + ownerUserID + `"}]}`},
		{name: "removes a pairing", method: "DELETE", path: one + "/pairings/" + childID, org: admin, status: 200,
			calls: []any{"remove", org, childID, ownerUserID, childID}},
		{name: "names HR reviewers", method: "PUT", path: one + "/hr-reviewers", org: admin, status: 200,
			body: `{"userIds":["` + ownerUserID + `"]}`, calls: []any{"hr", logoTeamID, childID, []string{ownerUserID}}},
		{name: "members name none", method: "PUT", path: one + "/hr-reviewers", org: member, status: 403,
			body: `{"userIds":[]}`},
		{name: "a team admin names none", method: "PUT", path: teamPath + "/" + childID + "/hr-reviewers",
			team: logoTeamStub{member: true, teamRole: "ADMIN"}, status: 404, body: `{"userIds":[]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &reviewCycleStub{err: tt.err}
			router := New(Service{
				Config: &Config{SubscriptionsEnabled: true},
				Logger: otelzap.New(zap.NewNop()),
				Cookie: routeCookieStub{},
				AccountServices: AccountServices{
					AuthDataSvc:  avatarAuthStub{user: registered},
					AlertDataSvc: routeAlertStub{},
				},
				TeamServices: TeamServices{
					TeamDataSvc:         tt.team,
					OrganizationDataSvc: scopeOrgStub{tt.org},
				},
				SessionServices: SessionServices{
					PokerDataSvc:      routePokerStub{},
					RetroDataSvc:      routeRetroStub{},
					StoryboardDataSvc: routeStoryboardStub{},
				},
				ReviewServices: ReviewServices{
					ReviewCycleDataSvc:    stub,
					ReviewTemplateDataSvc: cycleTemplateStub{},
				},
			}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.calls, stub.calls)
		})
	}
}
