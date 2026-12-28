package http

import (
	"encoding/xml"
	"net/http"
)

type sitemapURL struct {
	Loc string `xml:"loc"`
}

type sitemapDocument struct {
	XMLName xml.Name     `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	URLs    []sitemapURL `xml:"url"`
}

// publicPagePaths are the paths, below the path prefix, of the public pages this instance serves. Pages behind
// signing in are left out, and so are those of features that are turned off.
func (s *Service) publicPagePaths() []string {
	// guides stay readable when their feature is off
	paths := []string{
		"/", "/for-teams", "/daily-standup", "/guides", "/guides/agile-ceremonies",
		"/guides/story-mapping", "/guides/planning-poker", "/guides/retrospectives", "/guides/daily-standup",
		"/guides/sprint-planning", "/guides/sprint-review", "/guides/backlog-refinement",
		"/guides/ways-of-working", "/guides/scrum", "/guides/kanban", "/guides/shape-up", "/guides/choosing-a-way-of-working",
		"/guides/project-management",
		"/guides/release-planning",
		"/guides/prioritization",
		"/guides/test-management",
		"/guides/objectives-and-key-results",
		"/guides/team-agreements",
		"/guides/tech-debt",
		"/guides/blameless-postmortems",
		"/guides/customer-feedback-loops",
		"/guides/decision-records",
		"/guides/capacity-planning",
		"/guides/service-ownership",
		"/guides/feedback-and-growth",
		"/guides/soia-feedback",
		"/guides/receiving-feedback",
		"/guides/peer-feedback",
		"/guides/one-on-ones",
		"/guides/reviews-and-growth",
		"/guides/team-health-checks",
		"/guides/skills-matrix",
		"/guides/feedback-loops",
	}
	if s.Config.FeaturePoker {
		paths = append(paths, "/games")
	}
	if s.Config.FeatureRetro {
		paths = append(paths, "/retros")
	}
	if s.Config.FeatureSprintReview {
		paths = append(paths, "/sprint-reviews")
	}
	if s.Config.FeatureStoryboard {
		paths = append(paths, "/storyboards")
	}
	if s.Config.FeatureProject {
		paths = append(paths, "/projects")
	}
	if s.Config.OrganizationsEnabled {
		paths = append(paths, "/for-organizations")
	}
	if s.Config.SubscriptionsEnabled {
		paths = append(paths, "/subscriptions/pricing", "/self-hosting")
	}

	return paths
}

// handleRobots tells crawlers where the sitemap is, or keeps them out when indexing is turned off
func (s *Service) handleRobots() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body string
		if s.Config.SearchIndexing {
			body = "User-agent: *\nAllow: /\nDisallow: " + s.Config.PathPrefix + "/api/\n\nSitemap: " + s.baseURL() + "/sitemap.xml\n"
		} else {
			body = "User-agent: *\nDisallow: /\n"
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(body))
	}
}

// handleSitemap lists the public pages, using the instance's base URL and path prefix
func (s *Service) handleSitemap() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.SearchIndexing {
			http.NotFound(w, r)
			return
		}

		base := s.baseURL()
		doc := sitemapDocument{}
		for _, p := range s.publicPagePaths() {
			doc.URLs = append(doc.URLs, sitemapURL{Loc: base + p})
		}

		out, err := xml.MarshalIndent(doc, "", "  ")
		if err != nil {
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		_, _ = w.Write([]byte(xml.Header))
		_, _ = w.Write(out)
	}
}
