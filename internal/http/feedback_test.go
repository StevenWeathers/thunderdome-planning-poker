package http

import (
	"context"
	"errors"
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

type feedbackStub struct {
	FeedbackDataSvc
	WorkItemDataSvc
	err          error
	missing      bool
	requireLogin bool
	input        thunderdome.FeedbackPostInput
	voter        thunderdome.FeedbackVoter
	query        thunderdome.FeedbackPublicQuery
	portal       thunderdome.FeedbackPortalInput
	patch        thunderdome.FeedbackPostPatch
	link         thunderdome.FeedbackLinkInput
	item         thunderdome.ItemInput
	mergeInt     string
	voteAdd      int
	voteDel      int
	created      int
	blocked      []string
}

func (s *feedbackStub) RecordFeedbackBlocked(_ context.Context, _ string, reason string) error {
	s.blocked = append(s.blocked, reason)
	return nil
}

func (s *feedbackStub) FeedbackPortalProject(_ context.Context, slug string) (string, error) {
	if s.missing || slug == "gone" {
		return "", thunderdome.ErrFeedbackPortalNotFound
	}

	return scopeProjectID, nil
}

func (s *feedbackStub) GetPublicFeedbackPortal(context.Context, string) (*thunderdome.FeedbackPublicPortal, error) {
	return &thunderdome.FeedbackPublicPortal{Title: "Ideas", RequireLogin: s.requireLogin}, s.err
}

func (s *feedbackStub) FeedbackPortalRequiresLogin(context.Context, string) (bool, error) {
	return s.requireLogin, s.err
}

func (s *feedbackStub) ListPublicFeedbackPosts(_ context.Context, _ string, q thunderdome.FeedbackPublicQuery,
) (*thunderdome.FeedbackPublicPage, error) {
	s.query = q
	return &thunderdome.FeedbackPublicPage{Posts: []*thunderdome.FeedbackPublicPost{}}, s.err
}

func (s *feedbackStub) CreateFeedbackPost(_ context.Context, _ string, in thunderdome.FeedbackPostInput,
	voter thunderdome.FeedbackVoter,
) (*thunderdome.FeedbackSubmission, error) {
	s.created++
	s.input, s.voter = in, voter
	return &thunderdome.FeedbackSubmission{Pending: true}, s.err
}

func (s *feedbackStub) VoteFeedbackPost(_ context.Context, _ string, _ string, voter thunderdome.FeedbackVoter,
) (*thunderdome.FeedbackPublicPost, error) {
	s.voteAdd++
	s.voter = voter
	return &thunderdome.FeedbackPublicPost{}, s.err
}

func (s *feedbackStub) RemoveFeedbackVote(context.Context, string, string, string) (*thunderdome.FeedbackPublicPost, error) {
	s.voteDel++
	return &thunderdome.FeedbackPublicPost{}, s.err
}

func (s *feedbackStub) UnsubscribeFeedback(context.Context, string) error { return s.err }

func (s *feedbackStub) GetFeedbackPortal(context.Context, string) (*thunderdome.FeedbackPortal, error) {
	return &thunderdome.FeedbackPortal{}, s.err
}

func (s *feedbackStub) SaveFeedbackPortal(_ context.Context, _ string, in thunderdome.FeedbackPortalInput,
) (*thunderdome.FeedbackPortal, error) {
	s.portal = in
	return &thunderdome.FeedbackPortal{}, s.err
}

func (s *feedbackStub) ListFeedbackPosts(context.Context, string, thunderdome.FeedbackPostFilter,
) ([]*thunderdome.FeedbackPost, error) {
	return []*thunderdome.FeedbackPost{}, s.err
}

func (s *feedbackStub) UpdateFeedbackPost(_ context.Context, _ string, _ string, p thunderdome.FeedbackPostPatch,
) (*thunderdome.FeedbackPost, error) {
	s.patch = p
	return &thunderdome.FeedbackPost{}, s.err
}

func (s *feedbackStub) LinkFeedbackPost(_ context.Context, _ string, _ string, in thunderdome.FeedbackLinkInput,
) (*thunderdome.FeedbackPost, error) {
	s.link = in
	return &thunderdome.FeedbackPost{}, s.err
}

func (s *feedbackStub) CreateItemForFeedbackPost(_ context.Context, _ string, _ string, _ string,
	in thunderdome.ItemInput,
) (string, error) {
	s.item = in
	return scopeItemID, s.err
}

func (s *feedbackStub) GetItem(context.Context, string, string) (*thunderdome.Item, error) {
	return &thunderdome.Item{ID: scopeItemID}, nil
}

func (s *feedbackStub) GetFeedbackPost(context.Context, string, string) (*thunderdome.FeedbackPost, error) {
	return &thunderdome.FeedbackPost{}, nil
}

func (s *feedbackStub) SyncFeedbackStatuses(context.Context) error { return nil }

func (s *feedbackStub) MergeFeedbackPost(_ context.Context, _ string, _ string, into string,
) (*thunderdome.FeedbackPost, error) {
	s.mergeInt = into
	return &thunderdome.FeedbackPost{}, s.err
}

func (s *feedbackStub) GetItemFeedbackSummary(context.Context, string, string) (*thunderdome.FeedbackItemSummary, error) {
	return &thunderdome.FeedbackItemSummary{Posts: 2, Votes: 5, Requesters: 4}, s.err
}

type feedbackSubscriptionStub struct {
	SubscriptionDataSvc
	paid bool
}

func (s feedbackSubscriptionStub) ProjectIsSubscribed(context.Context, string) (bool, error) {
	return s.paid, nil
}

// feedbackCookieStub has no session unless it is signed in, as someone who isn't is
type feedbackCookieStub struct {
	CookieManager
	signedIn bool
}

func (c feedbackCookieStub) ValidateSessionCookie(http.ResponseWriter, *http.Request) (string, error) {
	if c.signedIn {
		return "session", nil
	}

	return "", errors.New("COOKIE_NOT_FOUND")
}

func feedbackHandler(role string, stub *feedbackStub, paid bool, config Config) http.Handler {
	config.FeatureProject = true
	config.FeatureProjectFeedbackPortal = true
	config.SubscriptionsEnabled = true
	if config.FeedbackPostLimit == 0 {
		config.FeedbackPostLimit = 5
	}
	if config.FeedbackVoteLimit == 0 {
		config.FeedbackVoteLimit = 30
	}

	return New(Service{
		Config: &config,
		Logger: otelzap.New(zap.NewNop()),
		Cookie: feedbackCookieStub{signedIn: role != "anonymous"},
		AccountServices: AccountServices{
			AuthDataSvc:         routeAuthStub{},
			AlertDataSvc:        routeAlertStub{},
			SubscriptionDataSvc: feedbackSubscriptionStub{paid: paid},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  feedbackProjectStub{codeLinkProjectStub{role: strings.TrimPrefix(role, "anonymous")}},
			FeedbackDataSvc: stub,
			WorkItemDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestPublicFeedback(t *testing.T) {
	const base = "/api/shared/feedback/acme"
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		paid   bool
		stub   feedbackStub
		config Config
		status int
		check  func(t *testing.T, s *feedbackStub)
	}{
		{name: "anyone reads a portal", method: http.MethodGet, path: base, paid: true, status: http.StatusOK},
		{name: "a portal that is off or unknown", method: http.MethodGet, path: "/api/shared/feedback/gone", paid: true,
			status: http.StatusNotFound},
		{name: "a project that is not subscribed has no portal", method: http.MethodGet, path: base, paid: false,
			status: http.StatusNotFound},
		{name: "lists with the query it was asked", method: http.MethodGet, paid: true, status: http.StatusOK,
			path: base + "/posts?sort=recent&search=dark&limit=500&offset=-3&voterId=browser-id-0001",
			check: func(t *testing.T, s *feedbackStub) {
				assert.Equal(t, "recent", s.query.Sort)
				assert.Equal(t, "dark", s.query.Search)
				assert.Equal(t, "a:browser-id-0001", s.query.VoterKey)
			}},
		{name: "lists with a category that is not an ID", method: http.MethodGet, paid: true,
			path: base + "/posts?categoryId=x", status: http.StatusBadRequest},
		{name: "lists with a voter ID that is not one", method: http.MethodGet, paid: true,
			path: base + "/posts?voterId=has%20spaces", status: http.StatusBadRequest},
		{name: "posts with the address as the follower", method: http.MethodPost, path: base + "/posts", paid: true,
			body:   `{"title":"  Dark mode ","body":"Please","authorEmail":"Ana@Example.com","voterId":"browser-id-0001"}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *feedbackStub) {
				assert.Equal(t, "Dark mode", s.input.Title)
				assert.Equal(t, "Ana@Example.com", s.voter.Email)
				assert.Equal(t, "a:browser-id-0001", s.voter.Key, "an address doesn't make another voter")
			}},
		{name: "posts as a browser without an address", method: http.MethodPost, path: base + "/posts", paid: true,
			body: `{"title":"Dark mode","voterId":"browser-id-0001"}`, status: http.StatusOK,
			check: func(t *testing.T, s *feedbackStub) { assert.Equal(t, "a:browser-id-0001", s.voter.Key) }},
		{name: "a post without a title", method: http.MethodPost, path: base + "/posts", paid: true,
			body: `{"title":"  "}`, status: http.StatusBadRequest},
		{name: "a post with an address that is not one", method: http.MethodPost, path: base + "/posts", paid: true,
			body: `{"title":"a","authorEmail":"nope"}`, status: http.StatusBadRequest},
		{name: "a post of a title that is too long", method: http.MethodPost, path: base + "/posts", paid: true,
			body:   `{"title":"` + strings.Repeat("a", thunderdome.FeedbackPostTitleMaxLength+1) + `"}`,
			status: http.StatusBadRequest},
		{name: "a program fills in the hidden field and keeps nothing", method: http.MethodPost, path: base + "/posts",
			paid: true, body: `{"title":"Buy pills","website":"http://spam"}`, status: http.StatusOK,
			config: Config{FeedbackGuard: FeedbackGuardConfig{Honeypot: true}},
			check:  func(t *testing.T, s *feedbackStub) { assert.Zero(t, s.created) }},
		{name: "a full queue", method: http.MethodPost, path: base + "/posts", paid: true, body: `{"title":"a"}`,
			stub: feedbackStub{err: thunderdome.ErrFeedbackQueueFull}, status: http.StatusConflict},
		{name: "a post in a project that is not subscribed", method: http.MethodPost, path: base + "/posts",
			body: `{"title":"a"}`, paid: false, status: http.StatusNotFound,
			check: func(t *testing.T, s *feedbackStub) { assert.Zero(t, s.created) }},
		{name: "votes as a browser", method: http.MethodPut, path: base + "/posts/" + scopeItemID + "/vote", paid: true,
			body: `{"voterId":"browser-id-0001"}`, status: http.StatusOK,
			check: func(t *testing.T, s *feedbackStub) { assert.Equal(t, 1, s.voteAdd) }},
		{name: "votes with nobody to count", method: http.MethodPut, path: base + "/posts/" + scopeItemID + "/vote",
			paid: true, body: `{}`, status: http.StatusBadRequest},
		{name: "votes on a closed post", method: http.MethodPut, path: base + "/posts/" + scopeItemID + "/vote",
			paid: true, body: `{"voterId":"browser-id-0001"}`, stub: feedbackStub{err: thunderdome.ErrFeedbackPostClosed},
			status: http.StatusConflict},
		{name: "a vote on a post that is not an ID", method: http.MethodPut, path: base + "/posts/nope/vote",
			paid: true, body: `{"voterId":"browser-id-0001"}`, status: http.StatusBadRequest},
		{name: "takes a vote back", method: http.MethodDelete, path: base + "/posts/" + scopeItemID + "/vote",
			paid: true, body: `{"voterId":"browser-id-0001"}`, status: http.StatusOK,
			check: func(t *testing.T, s *feedbackStub) { assert.Equal(t, 1, s.voteDel) }},
		{name: "unsubscribes", method: http.MethodPost, path: "/api/shared/feedback-unsubscribe", paid: true,
			body: `{"token":"abc"}`, status: http.StatusOK},
		{name: "unsubscribes with a link that was not sent", method: http.MethodPost,
			path: "/api/shared/feedback-unsubscribe", paid: true, body: `{"token":"abc"}`,
			stub: feedbackStub{err: thunderdome.ErrFeedbackUnsubscribeNotFound}, status: http.StatusNotFound},
		{name: "unsubscribes without a token", method: http.MethodPost, path: "/api/shared/feedback-unsubscribe",
			paid: true, body: `{}`, status: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := tt.stub
			handler := feedbackHandler("anonymous", &stub, tt.paid, tt.config)
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, &stub)
			}
		})
	}

	t.Run("one client can't send more posts than the limit", func(t *testing.T) {
		stub := &feedbackStub{}
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackPostLimit: 2})
		var codes []int
		for range 3 {
			req := httptest.NewRequest(http.MethodPost, base+"/posts", strings.NewReader(`{"title":"a"}`))
			req.RemoteAddr = "203.0.113.9:4000"
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			codes = append(codes, rec.Code)
		}
		assert.Equal(t, []int{http.StatusOK, http.StatusOK, http.StatusTooManyRequests}, codes)
		assert.Equal(t, 2, stub.created)

		req := httptest.NewRequest(http.MethodPost, base+"/posts", strings.NewReader(`{"title":"a"}`))
		req.RemoteAddr = "203.0.113.77:4000"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code, "another client isn't limited")
	})

	t.Run("a portal that is turned off by the instance has no public routes", func(t *testing.T) {
		handler := New(Service{
			Config: &Config{FeatureProject: true},
			Logger: otelzap.New(zap.NewNop()),
			Cookie: feedbackCookieStub{},
			AccountServices: AccountServices{
				AuthDataSvc:  routeAuthStub{},
				AlertDataSvc: routeAlertStub{},
			},
			SessionServices: SessionServices{
				PokerDataSvc:      routePokerStub{},
				RetroDataSvc:      routeRetroStub{},
				StoryboardDataSvc: routeStoryboardStub{},
			},
		}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base, nil))
		assert.NotEqual(t, http.StatusOK, rec.Code)
	})
}

func TestFeedbackModeration(t *testing.T) {
	const projectBase = "/api/projects/" + scopeProjectID + "/feedback"
	tests := []struct {
		name   string
		role   string
		method string
		path   string
		body   string
		paid   bool
		stub   feedbackStub
		status int
		check  func(t *testing.T, s *feedbackStub)
	}{
		{name: "an admin reads the settings", role: "ADMIN", method: http.MethodGet, path: projectBase + "/portal",
			status: http.StatusOK},
		{name: "a member can't", role: "MEMBER", method: http.MethodGet, path: projectBase + "/portal",
			status: http.StatusForbidden},
		{name: "an outsider can't", role: "", method: http.MethodGet, path: projectBase + "/posts",
			status: http.StatusForbidden},
		{name: "turning the portal on needs a subscription", role: "ADMIN", method: http.MethodPut,
			path: projectBase + "/portal", body: `{"enabled":true,"slug":"acme"}`, paid: false,
			status: http.StatusForbidden},
		{name: "turning the portal on", role: "ADMIN", method: http.MethodPut, path: projectBase + "/portal",
			body: `{"enabled":true,"slug":" Acme-Ideas ","title":" Ideas "}`, paid: true, status: http.StatusOK,
			check: func(t *testing.T, s *feedbackStub) {
				assert.Equal(t, "acme-ideas", s.portal.Slug)
				assert.Equal(t, "Ideas", s.portal.Title)
			}},
		{name: "turning the portal off needs no subscription", role: "ADMIN", method: http.MethodPut,
			path: projectBase + "/portal", body: `{"enabled":false}`, paid: false, status: http.StatusOK},
		{name: "an address that can't be used", role: "ADMIN", method: http.MethodPut, path: projectBase + "/portal",
			body: `{"enabled":true,"slug":"Not Allowed!"}`, paid: true, status: http.StatusBadRequest},
		{name: "an address that is taken", role: "ADMIN", method: http.MethodPut, path: projectBase + "/portal",
			body: `{"enabled":true,"slug":"acme"}`, paid: true, stub: feedbackStub{err: thunderdome.ErrFeedbackSlugTaken},
			status: http.StatusConflict},
		{name: "approves a post", role: "ADMIN", method: http.MethodPut, path: projectBase + "/posts/" + scopeItemID,
			body: `{"state":"open"}`, paid: true, status: http.StatusOK,
			check: func(t *testing.T, s *feedbackStub) { assert.Equal(t, "open", *s.patch.State) }},
		{name: "a state that is not one", role: "ADMIN", method: http.MethodPut, path: projectBase + "/posts/" + scopeItemID,
			body: `{"state":"merged"}`, paid: true, status: http.StatusBadRequest},
		{name: "a status that is not one", role: "ADMIN", method: http.MethodPut, path: projectBase + "/posts/" + scopeItemID,
			body: `{"status":"someday"}`, paid: true, status: http.StatusBadRequest},
		{name: "links a post to work", role: "ADMIN", method: http.MethodPut,
			path: projectBase + "/posts/" + scopeItemID + "/link", body: `{"itemId":"` + scopeItemID + `"}`, paid: true,
			status: http.StatusOK, check: func(t *testing.T, s *feedbackStub) { assert.Equal(t, scopeItemID, s.link.ItemID) }},
		{name: "links to work that is not an ID", role: "ADMIN", method: http.MethodPut,
			path: projectBase + "/posts/" + scopeItemID + "/link", body: `{"itemId":"nope"}`, paid: true,
			status: http.StatusBadRequest},
		{name: "creates a work item for a post", role: "ADMIN", method: http.MethodPost,
			path: projectBase + "/posts/" + scopeItemID + "/work-item", body: `{"title":" Build dark mode ","typeId":"` + scopeItemID + `"}`, paid: true,
			status: http.StatusOK, check: func(t *testing.T, s *feedbackStub) { assert.Equal(t, "Build dark mode", s.item.Title) }},
		{name: "a work item without a title", role: "ADMIN", method: http.MethodPost,
			path: projectBase + "/posts/" + scopeItemID + "/work-item", body: `{}`, paid: true,
			status: http.StatusBadRequest},
		{name: "a work item for a post that has work", role: "ADMIN", method: http.MethodPost,
			path: projectBase + "/posts/" + scopeItemID + "/work-item", body: `{"title":"a","typeId":"` + scopeItemID + `"}`, paid: true,
			stub: feedbackStub{err: thunderdome.ErrFeedbackPostLinked}, status: http.StatusConflict},
		{name: "a work item for a post that is not there", role: "ADMIN", method: http.MethodPost,
			path: projectBase + "/posts/" + scopeItemID + "/work-item", body: `{"title":"a","typeId":"` + scopeItemID + `"}`, paid: true,
			stub: feedbackStub{err: thunderdome.ErrFeedbackPostNotFound}, status: http.StatusNotFound},
		{name: "a member can't create a work item for a post", role: "MEMBER", method: http.MethodPost,
			path: projectBase + "/posts/" + scopeItemID + "/work-item", body: `{"title":"a","typeId":"` + scopeItemID + `"}`, paid: true,
			status: http.StatusForbidden},
		{name: "merges a post", role: "ADMIN", method: http.MethodPost,
			path: projectBase + "/posts/" + scopeItemID + "/merge", body: `{"intoId":"` + scopeProjectID + `"}`, paid: true,
			status: http.StatusOK, check: func(t *testing.T, s *feedbackStub) { assert.Equal(t, scopeProjectID, s.mergeInt) }},
		{name: "merges into nothing", role: "ADMIN", method: http.MethodPost,
			path: projectBase + "/posts/" + scopeItemID + "/merge", body: `{}`, paid: true, status: http.StatusBadRequest},
		{name: "merges into itself", role: "ADMIN", method: http.MethodPost,
			path: projectBase + "/posts/" + scopeItemID + "/merge", body: `{"intoId":"` + scopeItemID + `"}`, paid: true,
			stub: feedbackStub{err: thunderdome.ErrFeedbackMergeInvalid}, status: http.StatusBadRequest},
		{name: "deletes a post", role: "ADMIN", method: http.MethodDelete, path: projectBase + "/posts/" + scopeItemID,
			paid: true, stub: feedbackStub{err: thunderdome.ErrFeedbackPostNotFound}, status: http.StatusNotFound},
		{name: "adds a category with a trimmed name", role: "ADMIN", method: http.MethodPost,
			path: projectBase + "/categories", body: `{"name":" Reports "}`, paid: true, status: http.StatusOK},
		{name: "adds a category without a name", role: "ADMIN", method: http.MethodPost,
			path: projectBase + "/categories", body: `{"name":" "}`, paid: true, status: http.StatusBadRequest},
		{name: "adds a category in a project that is not subscribed", role: "ADMIN", method: http.MethodPost,
			path: projectBase + "/categories", body: `{"name":"Reports"}`, paid: false, status: http.StatusForbidden},
		{name: "a category that exists", role: "ADMIN", method: http.MethodPut,
			path: projectBase + "/categories/" + scopeItemID, body: `{"name":"Reports"}`, paid: true,
			stub: feedbackStub{err: thunderdome.ErrFeedbackCategoryExists}, status: http.StatusConflict},
		{name: "removes a category", role: "ADMIN", method: http.MethodDelete,
			path: projectBase + "/categories/" + scopeItemID, paid: false, status: http.StatusOK},
		{name: "lists with a state that is not one", role: "ADMIN", method: http.MethodGet,
			path: projectBase + "/posts?state=bogus", paid: true, status: http.StatusBadRequest},
		{name: "a reader sees how much work was asked for", role: "MEMBER", method: http.MethodGet,
			path: "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/feedback", paid: true,
			status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := tt.stub
			handler := feedbackHandler(tt.role, &stub, tt.paid, Config{})
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, &stub)
			}
		})
	}
}

type feedbackProjectStub struct{ codeLinkProjectStub }

func (feedbackProjectStub) IsProjectArchived(context.Context, string) (bool, error) {
	return false, nil
}

func (s *feedbackStub) DeleteFeedbackPost(context.Context, string, string) error { return s.err }

func (s *feedbackStub) DeleteFeedbackCategory(context.Context, string, string) error { return s.err }

func (s *feedbackStub) CreateFeedbackCategory(_ context.Context, _ string, in thunderdome.FeedbackCategoryInput,
) (*thunderdome.FeedbackCategory, error) {
	return &thunderdome.FeedbackCategory{Name: in.Name}, s.err
}

func (s *feedbackStub) UpdateFeedbackCategory(_ context.Context, _ string, _ string, in thunderdome.FeedbackCategoryInput,
) (*thunderdome.FeedbackCategory, error) {
	return &thunderdome.FeedbackCategory{Name: in.Name}, s.err
}

func TestPublicFeedbackRequireLogin(t *testing.T) {
	const base = "/api/shared/feedback/acme"
	votePath := base + "/posts/" + scopeItemID + "/vote"
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		role   string
		stub   feedbackStub
		config Config
		status int
		check  func(t *testing.T, s *feedbackStub, body string)
	}{
		{name: "a portal that asks refuses a post without a session", method: http.MethodPost, path: base + "/posts",
			body: `{"title":"a","voterId":"browser-id-0001"}`, role: "anonymous", stub: feedbackStub{requireLogin: true},
			status: http.StatusUnauthorized,
			check: func(t *testing.T, s *feedbackStub, body string) {
				assert.Zero(t, s.created)
				assert.Contains(t, body, "FEEDBACK_LOGIN_REQUIRED")
			}},
		{name: "a portal that asks refuses a vote without a session", method: http.MethodPut, path: votePath,
			body: `{"voterId":"browser-id-0001"}`, role: "anonymous", stub: feedbackStub{requireLogin: true},
			status: http.StatusUnauthorized,
			check:  func(t *testing.T, s *feedbackStub, _ string) { assert.Zero(t, s.voteAdd) }},
		{name: "a portal that asks refuses taking a vote back without a session", method: http.MethodDelete,
			path: votePath, body: `{"voterId":"browser-id-0001"}`, role: "anonymous",
			stub: feedbackStub{requireLogin: true}, status: http.StatusUnauthorized,
			check: func(t *testing.T, s *feedbackStub, _ string) { assert.Zero(t, s.voteDel) }},
		{name: "the instance asks for every portal", method: http.MethodPost, path: base + "/posts",
			body: `{"title":"a"}`, role: "anonymous", config: Config{FeedbackRequireLogin: true},
			status: http.StatusUnauthorized,
			check:  func(t *testing.T, s *feedbackStub, _ string) { assert.Zero(t, s.created) }},
		{name: "the instance asks for votes too", method: http.MethodPut, path: votePath,
			body: `{"voterId":"browser-id-0001"}`, role: "anonymous", config: Config{FeedbackRequireLogin: true},
			status: http.StatusUnauthorized},
		{name: "a browser ID is no account", method: http.MethodPost, path: base + "/posts",
			body: `{"title":"a","voterId":"browser-id-0001","userId":"u"}`, role: "anonymous",
			stub: feedbackStub{requireLogin: true}, status: http.StatusUnauthorized},
		{name: "a signed in person posts as their account", method: http.MethodPost, path: base + "/posts",
			body: `{"title":"a"}`, role: "MEMBER", stub: feedbackStub{requireLogin: true}, status: http.StatusOK,
			check: func(t *testing.T, s *feedbackStub, _ string) {
				assert.Equal(t, 1, s.created)
				assert.Equal(t, "u:"+ownerUserID, s.voter.Key)
				assert.Equal(t, ownerUserID, s.voter.UserID)
			}},
		{name: "a signed in person votes when the instance asks", method: http.MethodPut, path: votePath,
			body: `{}`, role: "MEMBER", config: Config{FeedbackRequireLogin: true}, status: http.StatusOK,
			check: func(t *testing.T, s *feedbackStub, _ string) { assert.Equal(t, 1, s.voteAdd) }},
		{name: "anyone still reads the portal that asks, which says so", method: http.MethodGet, path: base,
			role: "anonymous", stub: feedbackStub{requireLogin: true}, status: http.StatusOK,
			check: func(t *testing.T, _ *feedbackStub, body string) { assert.Contains(t, body, `"requireLogin":true`) }},
		{name: "the instance setting shows on every portal", method: http.MethodGet, path: base, role: "anonymous",
			config: Config{FeedbackRequireLogin: true}, status: http.StatusOK,
			check: func(t *testing.T, _ *feedbackStub, body string) { assert.Contains(t, body, `"requireLogin":true`) }},
		{name: "anyone still reads the posts of a portal that asks", method: http.MethodGet, path: base + "/posts",
			role: "anonymous", config: Config{FeedbackRequireLogin: true}, status: http.StatusOK},
		{name: "a portal that doesn't ask takes a post without a session", method: http.MethodPost,
			path: base + "/posts", body: `{"title":"a"}`, role: "anonymous", status: http.StatusOK,
			check: func(t *testing.T, s *feedbackStub, _ string) { assert.Equal(t, 1, s.created) }},
		{name: "a portal that is gone is not found before login is asked", method: http.MethodPost,
			path: "/api/shared/feedback/gone/posts", body: `{"title":"a"}`, role: "anonymous",
			config: Config{FeedbackRequireLogin: true}, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := tt.stub
			handler := feedbackHandler(tt.role, &stub, true, tt.config)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, &stub, rec.Body.String())
			}
		})
	}
}

// A portal an admin locked isn't found by the data service, so no public route serves it, but emails can still be stopped
func TestLockedPublicFeedbackPortal(t *testing.T) {
	const base = "/api/shared/feedback/acme"
	const vote = base + "/posts/" + scopeItemID + "/vote"
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{name: "the portal", method: http.MethodGet, path: base, status: http.StatusNotFound},
		{name: "its posts", method: http.MethodGet, path: base + "/posts", status: http.StatusNotFound},
		{name: "posting", method: http.MethodPost, path: base + "/posts", body: `{"title":"a"}`,
			status: http.StatusNotFound},
		{name: "voting", method: http.MethodPut, path: vote, body: `{"voterId":"browser-id-0001"}`,
			status: http.StatusNotFound},
		{name: "taking a vote back", method: http.MethodDelete, path: vote, body: `{"voterId":"browser-id-0001"}`,
			status: http.StatusNotFound},
		{name: "unsubscribing", method: http.MethodPost, path: "/api/shared/feedback-unsubscribe",
			body: `{"token":"0123456789012345678901234567890123456789012"}`, status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &feedbackStub{missing: true}
			handler := feedbackHandler("anonymous", stub, true, Config{})
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Zero(t, stub.created+stub.voteAdd+stub.voteDel)
		})
	}
}

func TestSaveLockedFeedbackPortal(t *testing.T) {
	stub := &feedbackStub{err: thunderdome.ErrPublicLinkLocked}
	handler := feedbackHandler("ADMIN", stub, true, Config{})
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPut,
		"/api/projects/"+scopeProjectID+"/feedback/portal", strings.NewReader(`{"enabled":true}`)))

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Contains(t, rec.Body.String(), "PUBLIC_LINK_LOCKED")
}
