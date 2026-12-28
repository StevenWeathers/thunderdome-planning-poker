package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestPageMetaFor(t *testing.T) {
	app := thunderdome.AppConfig{
		FeaturePoker: true, FeatureRetro: true, FeatureStoryboard: true, OrganizationsEnabled: true,
	}

	tests := []struct {
		name      string
		app       thunderdome.AppConfig
		base      string
		prefix    string
		path      string
		title     string
		canonical string
		robots    string
	}{
		{"the home page", app, "https://example.com", "", "/", defaultTitle, "https://example.com/", robotsListed},
		{"the home page where there are Sprint Reviews", thunderdome.AppConfig{FeatureSprintReview: true},
			"https://example.com", "", "/",
			"Thunderdome: Open Source Planning Poker, Retrospectives, Sprint Reviews, Story Mapping & Daily Standups",
			"https://example.com/", robotsListed},
		{"the Sprint Reviews page", thunderdome.AppConfig{FeatureSprintReview: true}, "https://example.com", "",
			"/sprint-reviews", "Online Sprint Reviews for Agile Teams | Thunderdome",
			"https://example.com/sprint-reviews", robotsListed},
		{"the Sprint Reviews page when they are off", app, "https://example.com", "", "/sprint-reviews",
			"Thunderdome", "", robotsUnlisted},
		{"the daily standup page", app, "https://example.com", "", "/daily-standup",
			"Async Daily Standup Tool | Thunderdome", "https://example.com/daily-standup", robotsListed},
		{"a trailing slash", app, "https://example.com", "", "/daily-standup/",
			"Async Daily Standup Tool | Thunderdome", "https://example.com/daily-standup", robotsListed},
		{"a path prefix, which the base URL carries", app, "https://example.com/thunderdome", "/thunderdome",
			"/thunderdome/retros", "Online Retrospectives for Agile Teams | Thunderdome",
			"https://example.com/thunderdome/retros", robotsListed},
		{"the home page under a path prefix", app, "https://example.com/thunderdome", "/thunderdome",
			"/thunderdome", defaultTitle, "https://example.com/thunderdome/", robotsListed},
		{"the guides index, whatever features are on", thunderdome.AppConfig{}, "https://example.com", "", "/guides",
			"Guides | Thunderdome", "https://example.com/guides", robotsListed},
		{"a guide category, whatever features are on", thunderdome.AppConfig{}, "https://example.com/thunderdome",
			"/thunderdome", "/thunderdome/guides/agile-ceremonies", "Agile Ceremonies Guides | Thunderdome",
			"https://example.com/thunderdome/guides/agile-ceremonies", robotsListed},
		{"the Ways of Working category", app, "https://example.com", "", "/guides/ways-of-working",
			"Ways of Working Guides | Thunderdome", "https://example.com/guides/ways-of-working", robotsListed},
		{"the Scrum guide", thunderdome.AppConfig{}, "https://example.com", "", "/guides/scrum",
			"Scrum Guide | Thunderdome", "https://example.com/guides/scrum", robotsListed},
		{"the Kanban guide", thunderdome.AppConfig{}, "https://example.com", "", "/guides/kanban",
			"Kanban Guide | Thunderdome", "https://example.com/guides/kanban", robotsListed},
		{"the guide to choosing a way of working", thunderdome.AppConfig{}, "https://example.com", "",
			"/guides/choosing-a-way-of-working", "Choosing a Way of Working Guide | Thunderdome",
			"https://example.com/guides/choosing-a-way-of-working", robotsListed},
		{"the project-management guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/project-management",
			"Project Management Guides | Thunderdome", "https://example.com/guides/project-management", robotsListed},
		{"the release-planning guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/release-planning",
			"Release Planning and Forecasting Guide | Thunderdome", "https://example.com/guides/release-planning", robotsListed},
		{"the prioritization guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/prioritization",
			"Prioritization Techniques Guide | Thunderdome", "https://example.com/guides/prioritization", robotsListed},
		{"the objectives-and-key-results guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/objectives-and-key-results",
			"Objectives and Key Results Guide | Thunderdome", "https://example.com/guides/objectives-and-key-results", robotsListed},
		{"the team-agreements guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/team-agreements",
			"Definition of Ready, Done and Working Agreements Guide | Thunderdome", "https://example.com/guides/team-agreements", robotsListed},
		{"the tech-debt guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/tech-debt",
			"Managing Tech Debt Guide | Thunderdome", "https://example.com/guides/tech-debt", robotsListed},
		{"the blameless-postmortems guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/blameless-postmortems",
			"Incidents and Blameless Postmortems Guide | Thunderdome", "https://example.com/guides/blameless-postmortems", robotsListed},
		{"the customer-feedback-loops guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/customer-feedback-loops",
			"Customer Feedback Loops Guide | Thunderdome", "https://example.com/guides/customer-feedback-loops", robotsListed},
		{"the decision-records guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/decision-records",
			"Decision Records and Team Documentation Guide | Thunderdome", "https://example.com/guides/decision-records", robotsListed},
		{"the capacity-planning guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/capacity-planning",
			"Capacity Planning Guide | Thunderdome", "https://example.com/guides/capacity-planning", robotsListed},
		{"the service-ownership guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/service-ownership",
			"Service Ownership Guide | Thunderdome", "https://example.com/guides/service-ownership", robotsListed},
		{"the feedback-and-growth guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/feedback-and-growth",
			"Feedback and Growth Guides | Thunderdome", "https://example.com/guides/feedback-and-growth", robotsListed},
		{"the soia-feedback guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/soia-feedback",
			"SOIA Feedback Guide | Thunderdome", "https://example.com/guides/soia-feedback", robotsListed},
		{"the receiving-feedback guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/receiving-feedback",
			"Receiving Feedback Guide | Thunderdome", "https://example.com/guides/receiving-feedback", robotsListed},
		{"the peer-feedback guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/peer-feedback",
			"Peer Feedback and Recognition Guide | Thunderdome", "https://example.com/guides/peer-feedback", robotsListed},
		{"the one-on-ones guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/one-on-ones",
			"One-on-Ones Guide | Thunderdome", "https://example.com/guides/one-on-ones", robotsListed},
		{"the reviews-and-growth guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/reviews-and-growth",
			"Performance Reviews and Growth Guide | Thunderdome", "https://example.com/guides/reviews-and-growth", robotsListed},
		{"the team-health-checks guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/team-health-checks",
			"Team Health Checks Guide | Thunderdome", "https://example.com/guides/team-health-checks", robotsListed},
		{"the skills-matrix guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/skills-matrix",
			"Skills Matrices Guide | Thunderdome", "https://example.com/guides/skills-matrix", robotsListed},
		{"the feedback-loops guide page", thunderdome.AppConfig{}, "https://example.com", "", "/guides/feedback-loops",
			"Feedback Loops in Agile Guide | Thunderdome", "https://example.com/guides/feedback-loops", robotsListed},
		{"a guide category that does not exist", app, "https://example.com", "", "/guides/no-such-category",
			"Thunderdome", "", robotsUnlisted},
		{"the story mapping guide, readable with its feature off", thunderdome.AppConfig{},
			"https://example.com/thunderdome", "/thunderdome", "/thunderdome/guides/story-mapping",
			"Story Mapping Guide | Thunderdome", "https://example.com/thunderdome/guides/story-mapping", robotsListed},
		{"the Planning Poker guide, readable with its feature off", thunderdome.AppConfig{},
			"https://example.com/thunderdome", "/thunderdome", "/thunderdome/guides/planning-poker",
			"Planning Poker Guide | Thunderdome", "https://example.com/thunderdome/guides/planning-poker", robotsListed},
		{"the Retrospectives guide, readable with its feature off", thunderdome.AppConfig{},
			"https://example.com/thunderdome", "/thunderdome", "/thunderdome/guides/retrospectives",
			"Retrospectives Guide | Thunderdome", "https://example.com/thunderdome/guides/retrospectives", robotsListed},
		{"the Daily Standup guide, readable with features off", thunderdome.AppConfig{},
			"https://example.com/thunderdome", "/thunderdome", "/thunderdome/guides/daily-standup",
			"Daily Standup Guide | Thunderdome", "https://example.com/thunderdome/guides/daily-standup", robotsListed},
		{"the Sprint Planning guide, readable with features off", thunderdome.AppConfig{},
			"https://example.com/thunderdome", "/thunderdome", "/thunderdome/guides/sprint-planning",
			"Sprint Planning Guide | Thunderdome", "https://example.com/thunderdome/guides/sprint-planning", robotsListed},
		{"the Sprint Review guide, readable with features off", thunderdome.AppConfig{},
			"https://example.com/thunderdome", "/thunderdome", "/thunderdome/guides/sprint-review",
			"Sprint Review Guide | Thunderdome", "https://example.com/thunderdome/guides/sprint-review", robotsListed},
		{"the Backlog Refinement guide, readable with features off", thunderdome.AppConfig{},
			"https://example.com/thunderdome", "/thunderdome", "/thunderdome/guides/backlog-refinement",
			"Backlog Refinement Guide | Thunderdome", "https://example.com/thunderdome/guides/backlog-refinement", robotsListed},
		{"a guide that doesn't exist", app, "https://example.com", "", "/guides/nothing", "Thunderdome", "",
			robotsUnlisted},
		{"a page of a feature that is off", thunderdome.AppConfig{}, "https://example.com", "", "/games",
			"Thunderdome", "", robotsUnlisted},
		{"a page that needs subscriptions, where there are none", app, "https://example.com", "",
			"/subscriptions/pricing", "Thunderdome", "", robotsUnlisted},
		{"the self-hosting page, where there are subscriptions", thunderdome.AppConfig{SubscriptionsEnabled: true},
			"https://example.com", "", "/self-hosting", "Self-Hosting Thunderdome", "https://example.com/self-hosting",
			robotsListed},
		{"the self-hosting page, where there are none", app, "https://example.com", "", "/self-hosting",
			"Thunderdome", "", robotsUnlisted},
		{"a page behind sign in", app, "https://example.com", "", "/team/6f1b0b9c-0000-0000-0000-000000000000/checkin",
			"Thunderdome", "", robotsUnlisted},
		{"a shared link, which is never listed or named", app, "https://example.com", "",
			"/shared/roadmaps/secret-token", "Thunderdome", "", robotsUnlisted},
		{"the dashboard", app, "https://example.com", "", "/dashboard", "Thunderdome", "", robotsUnlisted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pageMetaFor(tt.app, tt.base, tt.prefix, tt.path)

			assert.Equal(t, tt.title, got.Title)
			assert.Equal(t, tt.canonical, got.Canonical)
			assert.Equal(t, tt.robots, got.Robots)
			assert.NotEmpty(t, got.Description)
		})
	}
}

func TestPageMetaNamesTheAsyncDailyStandup(t *testing.T) {
	page := pageMetaFor(thunderdome.AppConfig{}, "https://example.com", "", "/daily-standup")

	assert.Contains(t, page.Title, "Daily Standup")
	assert.Contains(t, page.Description, "daily standup")
	assert.Contains(t, defaultDescription, "daily standups")
}

func TestHandleIndexTellsEachPageApart(t *testing.T) {
	const index = `<title>{{.Page.Title}}</title><meta name="description" content="{{.Page.Description}}">` +
		`<meta name="robots" content="{{.Page.Robots}}">` +
		`{{- if .Page.Canonical}}<link rel="canonical" href="{{.Page.Canonical}}">{{- end}}` +
		`<meta property="og:title" content="{{.Page.Title}}"><meta property="og:url" content="{{.Page.OGURL}}">`
	s := &Service{
		Config:          &Config{AppDomain: "example.com", SecureProtocol: true, PathPrefix: "/td", SearchIndexing: true},
		AccountServices: AccountServices{AlertDataSvc: alertsStub{}},
	}
	handler := s.handleIndex(
		fstest.MapFS{"index.html": {Data: []byte(index)}},
		thunderdome.UIConfig{AppConfig: thunderdome.AppConfig{PathPrefix: "/td"}},
	)

	get := func(path string) string {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		assert.Equal(t, http.StatusOK, rr.Code)

		return rr.Body.String()
	}

	t.Run("a public page has its own title, description, canonical link and preview", func(t *testing.T) {
		body := get("/td/daily-standup")

		assert.Contains(t, body, `<title>Async Daily Standup Tool | Thunderdome</title>`)
		assert.Contains(t, body, `content="index, follow"`)
		assert.Contains(t, body, `<link rel="canonical" href="https://example.com/td/daily-standup">`)
		assert.Contains(t, body, `<meta property="og:title" content="Async Daily Standup Tool | Thunderdome">`)
		assert.Contains(t, body, `<meta property="og:url" content="https://example.com/td/daily-standup">`)
		assert.Contains(t, body, "async daily standup", "the description is the page's own")
	})

	t.Run("an instance that keeps search engines out lists nothing", func(t *testing.T) {
		off := &Service{
			Config:          &Config{AppDomain: "example.com", PathPrefix: "/td"},
			AccountServices: AccountServices{AlertDataSvc: alertsStub{}},
		}
		rr := httptest.NewRecorder()
		off.handleIndex(fstest.MapFS{"index.html": {Data: []byte(index)}}, thunderdome.UIConfig{}).
			ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/td/daily-standup", nil))

		assert.Contains(t, rr.Body.String(), `content="noindex, nofollow"`)
	})

	t.Run("a page behind sign in is not listed and has no canonical link", func(t *testing.T) {
		body := get("/td/team/abc/checkin")

		assert.Contains(t, body, `content="noindex, nofollow"`)
		assert.NotContains(t, body, `rel="canonical"`)
		assert.NotContains(t, body, "abc", "the address is not echoed")
	})
}

func TestPageMetaForDescribesSprintReviewsOnlyWhereOn(t *testing.T) {
	for _, path := range []string{"/", "/private"} {
		t.Run(path, func(t *testing.T) {
			on := pageMetaFor(thunderdome.AppConfig{FeatureSprintReview: true}, "https://example.com", "", path)
			off := pageMetaFor(thunderdome.AppConfig{}, "https://example.com", "", path)

			assert.Contains(t, on.Description, "Sprint Reviews")
			assert.NotContains(t, off.Description, "Sprint Reviews")
		})
	}
}
