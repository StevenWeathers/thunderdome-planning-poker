package http

import (
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	robotsListed   = "index, follow"
	robotsUnlisted = "noindex, nofollow"

	defaultTitle       = "Thunderdome: Open Source Planning Poker, Retrospectives, Story Mapping & Daily Standups"
	defaultDescription = "Free, open source Planning Poker, retrospectives, story mapping and async daily standups for agile teams, in the room or across time zones."

	// what they say where Sprint Reviews are on
	sprintReviewDefaultTitle       = "Thunderdome: Open Source Planning Poker, Retrospectives, Sprint Reviews, Story Mapping & Daily Standups"
	sprintReviewDefaultDescription = "Free, open source Planning Poker, retrospectives, Sprint Reviews, story mapping and async daily standups for agile teams, in the room or across time zones."
)

// pageMeta is what a page says about itself to search engines and link previews
type pageMeta struct {
	Title       string
	Description string
	// Canonical is the address of a page that may be listed, which is empty for the rest
	Canonical string
	Robots    string
	// OGURL is the address a link preview names
	OGURL string
}

// publicPage is a page anyone can open without signing in, which search engines may list
type publicPage struct {
	title       string
	description string
	// enabled says whether this instance has the page, by its features
	enabled func(app thunderdome.AppConfig) bool
}

func always(thunderdome.AppConfig) bool { return true }

// publicPages are the pages that may be listed, by their path after the path prefix. Everything else is behind a
// sign in, so it is left out of search results.
var publicPages = map[string]publicPage{
	"/": {title: defaultTitle, description: defaultDescription, enabled: always},
	"/games": {
		title:       "Free Planning Poker for Agile Teams | Thunderdome",
		description: "Estimate stories together with free, open source Planning Poker. Vote live or asynchronously, or sort by affinity, with no user limits.",
		enabled:     func(a thunderdome.AppConfig) bool { return a.FeaturePoker },
	},
	"/retros": {
		title:       "Online Retrospectives for Agile Teams | Thunderdome",
		description: "Run guided retrospectives with templates, anonymous feedback, voting and action items that carry over to the next one. Free and open source.",
		enabled:     func(a thunderdome.AppConfig) bool { return a.FeatureRetro },
	},
	"/sprint-reviews": {
		title:       "Online Sprint Reviews for Agile Teams | Thunderdome",
		description: "Show what the sprint finished, collect live feedback from stakeholders and turn it into follow-ups, with a summary at the end. Free and open source.",
		enabled:     func(a thunderdome.AppConfig) bool { return a.FeatureSprintReview },
	},
	"/storyboards": {
		title:       "Story Mapping Tool for Product Teams | Thunderdome",
		description: "Map the user journey with goals, steps and stories, plan by release and work together in real time. Free and open source.",
		enabled:     func(a thunderdome.AppConfig) bool { return a.FeatureStoryboard },
	},
	"/projects": {
		title:       "Project Boards, Sprints and Reports | Thunderdome",
		description: "Boards, sprints, releases and reports for the work itself, in the same place as the games, retrospectives and storyboards that shape it.",
		enabled:     func(a thunderdome.AppConfig) bool { return a.FeatureProject },
	},
	"/daily-standup": {
		title:       "Async Daily Standup Tool | Thunderdome",
		description: "Run an async daily standup. Teammates check in when their day starts, blockers stand out, and the team meets only for what needs talking about.",
		enabled:     always,
	},
	"/guides": {
		title:       "Guides | Thunderdome",
		description: "Plain guides to how teams work: what each practice is, when to use it, how to run it step by step, and the pitfalls to avoid.",
		enabled:     always,
	},
	// a guide category is added here, and to the sitemap, with its first guide
	"/guides/agile-ceremonies": {
		title:       "Agile Ceremonies Guides | Thunderdome",
		description: "Guides to the agile ceremonies: the events and practices a team repeats to plan, build, review and improve its work.",
		enabled:     always,
	},
	"/guides/story-mapping": {
		title:       "Story Mapping Guide | Thunderdome",
		description: "Learn user story mapping: the backbone, personas and journeys, running a mapping workshop, slicing releases and a worked example.",
		enabled:     always,
	},
	"/guides/planning-poker": {
		title:       "Planning Poker Guide | Thunderdome",
		description: "Learn Planning Poker: story points, estimation scales, private voting and reveal, discussing outliers, async voting and pitfalls to avoid.",
		enabled:     always,
	},
	"/guides/retrospectives": {
		title:       "Retrospectives Guide | Thunderdome",
		description: "Learn agile retrospectives: the stages, common formats, psychological safety, facilitation, action items with owners and pitfalls.",
		enabled:     always,
	},
	"/guides/daily-standup": {
		title:       "Daily Standup Guide | Thunderdome",
		description: "Learn the daily standup: the three questions or walking the board, live or async across time zones, blockers, parking lots and pitfalls.",
		enabled:     always,
	},
	"/guides/sprint-planning": {
		title:       "Sprint Planning Guide | Thunderdome",
		description: "Learn Sprint Planning: the sprint goal, capacity and velocity, Definition of Ready, how Kanban teams differ and pitfalls to avoid.",
		enabled:     always,
	},
	"/guides/sprint-review": {
		title:       "Sprint Review Guide | Thunderdome",
		description: "Learn the Sprint Review: inspecting the increment with stakeholders, an agenda, gathering feedback and how it differs from a retrospective.",
		enabled:     always,
	},
	"/guides/backlog-refinement": {
		title:       "Backlog Refinement Guide | Thunderdome",
		description: "Learn Backlog Refinement: splitting stories, acceptance criteria, INVEST, Definition of Ready, cadence, attendees and pitfalls.",
		enabled:     always,
	},
	"/guides/ways-of-working": {
		title:       "Ways of Working Guides | Thunderdome",
		description: "Guides to Scrum, Kanban and choosing a way of working, agile or not: how work is planned, limited, finished and improved.",
		enabled:     always,
	},
	"/guides/scrum": {
		title:       "Scrum Guide | Thunderdome",
		description: "Learn Scrum: accountabilities, events and artifacts, the Product Goal, Sprint Goal and Definition of Done, and pitfalls to avoid.",
		enabled:     always,
	},
	"/guides/kanban": {
		title:       "Kanban Guide | Thunderdome",
		description: "Learn Kanban: visualizing work, pull, WIP limits, cycle time, throughput, card age, cumulative flow and forecasting.",
		enabled:     always,
	},
	"/guides/shape-up": {
		title:       "Shape Up Guide | Thunderdome",
		description: "Learn Shape Up: appetite, shaping and pitches, the betting table, six week cycles, cooldown, scopes and hill charts.",
		enabled:     always,
	},
	"/guides/choosing-a-way-of-working": {
		title:       "Choosing a Way of Working Guide | Thunderdome",
		description: "Compare Scrum, Kanban and Shape Up: cadence, commitment, roles and planning, which suits which work, and mixing them.",
		enabled:     always,
	},
	"/guides/project-management": {
		title:       "Project Management Guides | Thunderdome",
		description: "Guides to release planning, prioritization, objectives, team agreements, tech debt, incidents, capacity and more.",
		enabled:     always,
	},
	"/guides/release-planning": {
		title:       "Release Planning and Forecasting Guide | Thunderdome",
		description: "Learn release planning: slicing releases, forecasting from throughput, confidence levels, roadmaps and changes of plan.",
		enabled:     always,
	},
	"/guides/test-management": {
		title:       "Test Management Guide | Thunderdome",
		description: "Learn test management: test cases, plans and runs, recording results, raising bugs and proving requirements.",
		enabled:     always,
	},
	"/guides/prioritization": {
		title:       "Prioritization Techniques Guide | Thunderdome",
		description: "Learn prioritization: value against effort, RICE, WSJF, MoSCoW, cost of delay, who decides and how to say no.",
		enabled:     always,
	},
	"/guides/objectives-and-key-results": {
		title:       "Objectives and Key Results Guide | Thunderdome",
		description: "Learn OKRs: writing objectives and key results, check-ins and confidence, alignment across teams and pitfalls.",
		enabled:     always,
	},
	"/guides/team-agreements": {
		title:       "Definition of Ready, Done and Working Agreements Guide | Thunderdome",
		description: "Learn working agreements, Definition of Done and Definition of Ready, with examples, how to write them and pitfalls.",
		enabled:     always,
	},
	"/guides/tech-debt": {
		title:       "Managing Tech Debt Guide | Thunderdome",
		description: "Learn to manage tech debt: what it is and is not, recording its cost, showing stakeholders and making room to repay it.",
		enabled:     always,
	},
	"/guides/blameless-postmortems": {
		title:       "Incidents and Blameless Postmortems Guide | Thunderdome",
		description: "Learn incident response and blameless postmortems: roles, timelines, contributing factors and follow up actions.",
		enabled:     always,
	},
	"/guides/customer-feedback-loops": {
		title:       "Customer Feedback Loops Guide | Thunderdome",
		description: "Learn to close customer feedback loops: collecting, voting, triage, moderation, saying no and weighing votes.",
		enabled:     always,
	},
	"/guides/decision-records": {
		title:       "Decision Records and Team Documentation Guide | Thunderdome",
		description: "Learn decision records and team documentation: writing a record, runbooks, keeping pages current and superseding.",
		enabled:     always,
	},
	"/guides/capacity-planning": {
		title:       "Capacity Planning Guide | Thunderdome",
		description: "Learn capacity planning: capacity and velocity, availability, time off, holidays, workload across projects.",
		enabled:     always,
	},
	"/guides/service-ownership": {
		title:       "Service Ownership Guide | Thunderdome",
		description: "Learn service ownership: what owning a service means, service catalogs, dependencies and handing over.",
		enabled:     always,
	},
	"/guides/feedback-and-growth": {
		title:       "Feedback and Growth Guides | Thunderdome",
		description: "Guides to giving and receiving feedback, one-on-ones, reviews, health checks, skills matrices and feedback loops.",
		enabled:     always,
	},
	"/guides/soia-feedback": {
		title:       "SOIA Feedback Guide | Thunderdome",
		description: "Learn SOIA feedback: situation, observation, impact and action, with good and poor examples and how it compares with SBI.",
		enabled:     always,
	},
	"/guides/receiving-feedback": {
		title:       "Receiving Feedback Guide | Thunderdome",
		description: "Learn to receive feedback: listening without defending, asking for examples, deciding what to act on and following up.",
		enabled:     always,
	},
	"/guides/peer-feedback": {
		title:       "Peer Feedback and Recognition Guide | Thunderdome",
		description: "Learn peer feedback and recognition: timely praise, public or private, anonymous or named peer reviews and pitfalls.",
		enabled:     always,
	},
	"/guides/one-on-ones": {
		title:       "One-on-Ones Guide | Thunderdome",
		description: "Learn one-on-ones: cadence and length, a shared agenda, questions that open a conversation and following through.",
		enabled:     always,
	},
	"/guides/reviews-and-growth": {
		title:       "Performance Reviews and Growth Guide | Thunderdome",
		description: "Learn performance reviews: self, peer and upward reviews, cycles, competencies, personal goals and growth plans.",
		enabled:     always,
	},
	"/guides/team-health-checks": {
		title:       "Team Health Checks Guide | Thunderdome",
		description: "Learn team health checks: choosing questions and cadence, anonymity, discussing results and acting on trends.",
		enabled:     always,
	},
	"/guides/skills-matrix": {
		title:       "Skills Matrices Guide | Thunderdome",
		description: "Learn skills matrices: choosing skills and levels, self assessment, finding gaps, planning learning and certifications.",
		enabled:     always,
	},
	"/guides/feedback-loops": {
		title:       "Feedback Loops in Agile Guide | Thunderdome",
		description: "Learn the feedback loops of agile work, from standup to customer feedback, how to shorten them and spot broken ones.",
		enabled:     always,
	},
	"/for-teams": {
		title:       "Team Goals, Services and Ways of Working | Thunderdome",
		description: "Go beyond the ceremonies with goals, services, people and the way you work together, from a single team to an organization with departments.",
		enabled:     always,
	},
	"/for-organizations": {
		title:       "People, Skills and Growth for Organizations | Thunderdome",
		description: "Structure, skills, reviews, growth and recognition, right beside the work your teams already plan in Thunderdome.",
		enabled:     func(a thunderdome.AppConfig) bool { return a.OrganizationsEnabled },
	},
	"/subscriptions/pricing": {
		title:       "Pricing | Thunderdome",
		description: "Thunderdome's core tools are free and open source. Compare what the Team and Organization plans add.",
		enabled:     func(a thunderdome.AppConfig) bool { return a.SubscriptionsEnabled },
	},
	"/self-hosting": {
		title:       "Self-Hosting Thunderdome",
		description: "Decide between self-hosting Thunderdome and the hosted service: cost, data ownership, sign in, administration and what you take on.",
		enabled:     func(a thunderdome.AppConfig) bool { return a.SubscriptionsEnabled },
	},
	"/open-source": {
		title:       "Open Source | Thunderdome",
		description: "Thunderdome is open source. Read how it is built and kept going, and how to run it yourself.",
		enabled:     always,
	},
}

// defaultsFor is the title and description of the home page, which name only the ceremonies the instance has
func defaultsFor(app thunderdome.AppConfig) (string, string) {
	if app.FeatureSprintReview {
		return sprintReviewDefaultTitle, sprintReviewDefaultDescription
	}

	return defaultTitle, defaultDescription
}

// pageMetaFor says what to tell search engines and link previews about the page at the path, which is the whole path
// of the request, honoring the path prefix and the base URL the instance is reached at. A page that isn't public gets
// the default title and is not listed.
func pageMetaFor(app thunderdome.AppConfig, baseURL string, prefix string, path string) pageMeta {
	route := strings.TrimPrefix(path, prefix)
	route = strings.TrimRight(route, "/")
	if route == "" {
		route = "/"
	}

	homeTitle, homeDescription := defaultsFor(app)

	if page, ok := publicPages[route]; ok && page.enabled(app) {
		if route == "/" {
			page.title, page.description = homeTitle, homeDescription
		}

		address := baseURL + route
		if route == "/" {
			address = baseURL + "/"
		}

		return pageMeta{
			Title: page.title, Description: page.description, Canonical: address, Robots: robotsListed, OGURL: address,
		}
	}

	return pageMeta{
		Title: "Thunderdome", Description: homeDescription, Robots: robotsUnlisted, OGURL: baseURL + "/",
	}
}
