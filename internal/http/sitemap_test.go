package http

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sitemapLocs(t *testing.T, body []byte) []string {
	t.Helper()
	var doc sitemapDocument
	require.NoError(t, xml.Unmarshal(body, &doc))
	locs := make([]string, 0, len(doc.URLs))
	for _, u := range doc.URLs {
		locs = append(locs, u.Loc)
	}

	return locs
}

func TestHandleSitemap(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		want   []string
	}{
		{
			name:   "only the pages of enabled features, under the base URL",
			config: Config{AppDomain: "example.com", SecureProtocol: true, SearchIndexing: true, FeaturePoker: true},
			want: []string{
				"https://example.com/", "https://example.com/for-teams", "https://example.com/daily-standup",
				"https://example.com/guides", "https://example.com/guides/agile-ceremonies", "https://example.com/guides/story-mapping", "https://example.com/guides/planning-poker", "https://example.com/guides/retrospectives", "https://example.com/guides/daily-standup", "https://example.com/guides/sprint-planning", "https://example.com/guides/sprint-review", "https://example.com/guides/backlog-refinement", "https://example.com/guides/ways-of-working", "https://example.com/guides/scrum", "https://example.com/guides/kanban", "https://example.com/guides/shape-up", "https://example.com/guides/choosing-a-way-of-working", "https://example.com/guides/project-management", "https://example.com/guides/release-planning", "https://example.com/guides/prioritization", "https://example.com/guides/test-management", "https://example.com/guides/objectives-and-key-results", "https://example.com/guides/team-agreements", "https://example.com/guides/tech-debt", "https://example.com/guides/blameless-postmortems", "https://example.com/guides/customer-feedback-loops", "https://example.com/guides/decision-records", "https://example.com/guides/capacity-planning", "https://example.com/guides/service-ownership", "https://example.com/guides/feedback-and-growth", "https://example.com/guides/soia-feedback", "https://example.com/guides/receiving-feedback", "https://example.com/guides/peer-feedback", "https://example.com/guides/one-on-ones", "https://example.com/guides/reviews-and-growth", "https://example.com/guides/team-health-checks", "https://example.com/guides/skills-matrix", "https://example.com/guides/feedback-loops", "https://example.com/games",
			},
		},
		{
			name: "every page when everything is enabled, behind the path prefix",
			config: Config{
				AppDomain: "example.com", SecureProtocol: true, PathPrefix: "/td", SearchIndexing: true,
				FeaturePoker: true, FeatureRetro: true, FeatureSprintReview: true, FeatureStoryboard: true,
				FeatureProject:       true,
				OrganizationsEnabled: true, SubscriptionsEnabled: true,
			},
			want: []string{
				"https://example.com/td/", "https://example.com/td/for-teams", "https://example.com/td/daily-standup",
				"https://example.com/td/guides", "https://example.com/td/guides/agile-ceremonies", "https://example.com/td/guides/story-mapping", "https://example.com/td/guides/planning-poker", "https://example.com/td/guides/retrospectives", "https://example.com/td/guides/daily-standup", "https://example.com/td/guides/sprint-planning", "https://example.com/td/guides/sprint-review", "https://example.com/td/guides/backlog-refinement",
				"https://example.com/td/guides/ways-of-working", "https://example.com/td/guides/scrum",
				"https://example.com/td/guides/kanban", "https://example.com/td/guides/shape-up", "https://example.com/td/guides/choosing-a-way-of-working",
				"https://example.com/td/guides/project-management", "https://example.com/td/guides/release-planning", "https://example.com/td/guides/prioritization", "https://example.com/td/guides/test-management", "https://example.com/td/guides/objectives-and-key-results", "https://example.com/td/guides/team-agreements", "https://example.com/td/guides/tech-debt", "https://example.com/td/guides/blameless-postmortems", "https://example.com/td/guides/customer-feedback-loops", "https://example.com/td/guides/decision-records", "https://example.com/td/guides/capacity-planning", "https://example.com/td/guides/service-ownership", "https://example.com/td/guides/feedback-and-growth", "https://example.com/td/guides/soia-feedback", "https://example.com/td/guides/receiving-feedback", "https://example.com/td/guides/peer-feedback", "https://example.com/td/guides/one-on-ones", "https://example.com/td/guides/reviews-and-growth", "https://example.com/td/guides/team-health-checks", "https://example.com/td/guides/skills-matrix", "https://example.com/td/guides/feedback-loops",
				"https://example.com/td/games",
				"https://example.com/td/retros", "https://example.com/td/sprint-reviews",
				"https://example.com/td/storyboards", "https://example.com/td/projects",
				"https://example.com/td/for-organizations", "https://example.com/td/subscriptions/pricing",
				"https://example.com/td/self-hosting",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{Config: &tt.config}
			w := httptest.NewRecorder()
			s.handleSitemap()(w, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))

			assert.Equal(t, http.StatusOK, w.Code)
			assert.Contains(t, w.Header().Get("Content-Type"), "application/xml")
			assert.Equal(t, tt.want, sitemapLocs(t, w.Body.Bytes()))
		})
	}

	t.Run("not served when indexing is off", func(t *testing.T) {
		s := &Service{Config: &Config{AppDomain: "example.com", FeaturePoker: true}}
		w := httptest.NewRecorder()
		s.handleSitemap()(w, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestHandleRobots(t *testing.T) {
	t.Run("points to the sitemap and keeps the API out", func(t *testing.T) {
		s := &Service{Config: &Config{AppDomain: "example.com", SecureProtocol: true, PathPrefix: "/td", SearchIndexing: true}}
		w := httptest.NewRecorder()
		s.handleRobots()(w, httptest.NewRequest(http.MethodGet, "/td/robots.txt", nil))

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Header().Get("Content-Type"), "text/plain")
		assert.Contains(t, w.Body.String(), "Sitemap: https://example.com/td/sitemap.xml\n")
		assert.Contains(t, w.Body.String(), "Disallow: /td/api/\n")
	})
	t.Run("disallows everything when indexing is off", func(t *testing.T) {
		s := &Service{Config: &Config{AppDomain: "example.com"}}
		w := httptest.NewRecorder()
		s.handleRobots()(w, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))

		assert.Equal(t, "User-agent: *\nDisallow: /\n", w.Body.String())
	})
}
