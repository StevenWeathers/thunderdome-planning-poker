package thunderdome

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// CatalogServiceNameMaxLength is the longest service name
	CatalogServiceNameMaxLength = 100
	// CatalogServiceDescriptionMaxLength is the longest service description
	CatalogServiceDescriptionMaxLength = 2000
	// CatalogServiceMaxLinks is the most links a service has
	CatalogServiceMaxLinks = 20
	// CatalogServiceLinkNameMaxLength is the longest name of a link
	CatalogServiceLinkNameMaxLength = 100
	// CatalogServiceLinkURLMaxLength is the longest address of a link
	CatalogServiceLinkURLMaxLength = 2000
	// CatalogServiceMaxLabels is the most labels a service has
	CatalogServiceMaxLabels = 20
	// CatalogServiceLabelMaxLength is the longest label
	CatalogServiceLabelMaxLength = 30
	// CatalogServiceMaxDependencies is the most services one depends on
	CatalogServiceMaxDependencies = 50
	// CatalogServiceMaxRelated is the most projects, wiki pages, work items or releases of each a service is linked to
	CatalogServiceMaxRelated = 200
	// CatalogServiceMaxTier is the lowest tier, 1 being the most critical
	CatalogServiceMaxTier = 4
	// CatalogSearchMaxLength is the longest text to find a service or what to link it to by
	CatalogSearchMaxLength = 100
	// CatalogCandidatesLimit is the most things offered to link a service to
	CatalogCandidatesLimit = 20
)

// How far along a service is
const (
	CatalogLifecycleExperimental = "experimental"
	CatalogLifecycleProduction   = "production"
	CatalogLifecycleDeprecated   = "deprecated"
)

// CatalogLifecycles are the lifecycles a service may be in
var CatalogLifecycles = []string{CatalogLifecycleExperimental, CatalogLifecycleProduction, CatalogLifecycleDeprecated}

// What a link of a service points to
const (
	CatalogLinkRepository    = "repository"
	CatalogLinkDashboard     = "dashboard"
	CatalogLinkOnCall        = "on_call"
	CatalogLinkDocumentation = "documentation"
	CatalogLinkOther         = "other"
)

// CatalogLinkKinds are the kinds of link a service may have
var CatalogLinkKinds = []string{
	CatalogLinkRepository, CatalogLinkDashboard, CatalogLinkOnCall, CatalogLinkDocumentation, CatalogLinkOther,
}

// What a service is linked to besides the services it depends on
const (
	CatalogRelatedProjects  = "projects"
	CatalogRelatedWikiPages = "wiki-pages"
	CatalogRelatedItems     = "items"
	CatalogRelatedReleases  = "releases"
)

// CatalogRelatedKinds are the kinds of thing a service is linked to
var CatalogRelatedKinds = []string{
	CatalogRelatedProjects, CatalogRelatedWikiPages, CatalogRelatedItems, CatalogRelatedReleases,
}

var (
	// ErrCatalogServiceNotFound is returned when the owner has no such service
	ErrCatalogServiceNotFound = errors.New("CATALOG_SERVICE_NOT_FOUND")
	// ErrCatalogServiceExists is returned when the owner already has a service of that name
	ErrCatalogServiceExists = errors.New("CATALOG_SERVICE_EXISTS")
	// ErrCatalogServiceInvalid is returned when a service field is missing, too long or not one of the choices, or its
	// owning team, or what it depends on, isn't in the owner
	ErrCatalogServiceInvalid = errors.New("CATALOG_SERVICE_INVALID")
	// ErrCatalogRelatedInvalid is returned when what a service is linked to isn't there, the person can't open it, or
	// it isn't in the owner of the service
	ErrCatalogRelatedInvalid = errors.New("CATALOG_RELATED_INVALID")
	// ErrCatalogRelatedFull is returned when a service is linked to as many of a kind as it may be
	ErrCatalogRelatedFull = errors.New("CATALOG_RELATED_FULL")
)

// CatalogScope names what owns a service, one of its IDs is set
type CatalogScope struct {
	TeamID         string
	DepartmentID   string
	OrganizationID string
}

// CatalogLink is where something about a service is, such as its code or its dashboard
type CatalogLink struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// CatalogServiceRef is a service named by what another lists
type CatalogServiceRef struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Lifecycle string `json:"lifecycle"`
}

// CatalogRelated is a project, wiki page, work item or release a service is linked to
type CatalogRelated struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Key is the work item's key, and Detail what else is worth saying of the thing, such as its project
	Key    string `json:"key,omitempty"`
	Detail string `json:"detail,omitempty"`
	// ProjectID and OwnerPath say where to find it: a work item or release by its project, a wiki page by its owner
	ProjectID string `json:"projectId,omitempty"`
	// WikiOwner is the path the page's wiki is at, such as teams/{id} or projects/{id}
	WikiOwner string `json:"wikiOwner,omitempty"`
}

// CatalogService is something a team runs, and what it is, who owns it and what it is tied to
type CatalogService struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Lifecycle   string `json:"lifecycle"`
	// Tier is 1 for the most critical to 4, and 0 when it isn't set
	Tier int `json:"tier"`
	// OwnerTeamID is the team that runs the service, empty when none does
	OwnerTeamID   string   `json:"ownerTeamId,omitempty"`
	OwnerTeamName string   `json:"ownerTeamName,omitempty"`
	Labels        []string `json:"labels"`
	// the owner of the entry, only the one it has is set. A department's organization is given too, for its page.
	TeamID         string    `json:"teamId,omitempty"`
	DepartmentID   string    `json:"departmentId,omitempty"`
	OrganizationID string    `json:"organizationId,omitempty"`
	DependsOnCount int       `json:"dependsOnCount"`
	UsedByCount    int       `json:"usedByCount"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// CatalogRunbook is a runbook, a wiki page, that a service is linked to
type CatalogRunbook struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Severity is the worst incident it is for, empty for any
	Severity string `json:"severity"`
	// LastTestedOn is the day it was last followed through, as YYYY-MM-DD, empty for never
	LastTestedOn string `json:"lastTestedOn"`
	// Verification is unverified, verified, expiring or expired, as the page's is
	Verification string `json:"verification"`
	// WikiOwner is the path the page's wiki is at, such as /team/{id} or /projects/{id}
	WikiOwner string `json:"wikiOwner"`
}

// CatalogServiceDetail is a service with everything it is tied to
type CatalogServiceDetail struct {
	CatalogService
	Links     []CatalogLink       `json:"links"`
	DependsOn []CatalogServiceRef `json:"dependsOn"`
	UsedBy    []CatalogServiceRef `json:"usedBy"`
	Projects  []CatalogRelated    `json:"projects"`
	WikiPages []CatalogRelated    `json:"wikiPages"`
	// Runbooks are the linked wiki pages that are runbooks, which WikiPages lists too
	Runbooks []CatalogRunbook `json:"runbooks"`
	Items    []CatalogRelated `json:"items"`
	Releases []CatalogRelated `json:"releases"`
}

// CatalogServiceInput holds the values a service is created or replaced with
type CatalogServiceInput struct {
	Name        string
	Description string
	Lifecycle   string
	Tier        int
	// OwnerTeamID is the team that runs the service, empty for none
	OwnerTeamID string
	Labels      []string
	Links       []CatalogLink
	// DependsOn are the IDs of the services it depends on, which are in the same owner
	DependsOn []string
}

// Normalize tidies and validates the input
func (i *CatalogServiceInput) Normalize() error {
	i.Name = strings.TrimSpace(strings.ToValidUTF8(i.Name, ""))
	i.Description = strings.TrimSpace(strings.ToValidUTF8(i.Description, ""))
	i.Lifecycle = strings.TrimSpace(i.Lifecycle)
	if i.Lifecycle == "" {
		i.Lifecycle = CatalogLifecycleExperimental
	}
	if i.Name == "" || utf8.RuneCountInString(i.Name) > CatalogServiceNameMaxLength ||
		utf8.RuneCountInString(i.Description) > CatalogServiceDescriptionMaxLength ||
		!slices.Contains(CatalogLifecycles, i.Lifecycle) || i.Tier < 0 || i.Tier > CatalogServiceMaxTier {
		return ErrCatalogServiceInvalid
	}

	labels := make([]string, 0, len(i.Labels))
	for _, label := range i.Labels {
		label = strings.ToLower(strings.TrimSpace(strings.ToValidUTF8(label, "")))
		if label == "" || slices.Contains(labels, label) {
			continue
		}
		if utf8.RuneCountInString(label) > CatalogServiceLabelMaxLength {
			return ErrCatalogServiceInvalid
		}
		labels = append(labels, label)
	}
	if len(labels) > CatalogServiceMaxLabels {
		return ErrCatalogServiceInvalid
	}
	i.Labels = labels

	if len(i.Links) > CatalogServiceMaxLinks {
		return ErrCatalogServiceInvalid
	}
	links := make([]CatalogLink, 0, len(i.Links))
	for _, link := range i.Links {
		link.Name = strings.TrimSpace(strings.ToValidUTF8(link.Name, ""))
		link.URL = strings.TrimSpace(strings.ToValidUTF8(link.URL, ""))
		if link.Kind == "" {
			link.Kind = CatalogLinkOther
		}
		if !slices.Contains(CatalogLinkKinds, link.Kind) || link.Name == "" ||
			utf8.RuneCountInString(link.Name) > CatalogServiceLinkNameMaxLength || !validCatalogURL(link.URL) {
			return ErrCatalogServiceInvalid
		}
		links = append(links, link)
	}
	i.Links = links

	if len(i.DependsOn) > CatalogServiceMaxDependencies {
		return ErrCatalogServiceInvalid
	}
	depends := make([]string, 0, len(i.DependsOn))
	for _, id := range i.DependsOn {
		if id != "" && !slices.Contains(depends, id) {
			depends = append(depends, id)
		}
	}
	i.DependsOn = depends

	return nil
}

// validCatalogURL says whether the address is one of a web page, as the link is followed by whoever reads it
func validCatalogURL(address string) bool {
	if address == "" || utf8.RuneCountInString(address) > CatalogServiceLinkURLMaxLength {
		return false
	}
	parsed, err := url.Parse(address)

	return err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}

// CatalogFilter narrows the services listed
type CatalogFilter struct {
	// Text is found in the name or description
	Text string
	// OwnerTeamID lists the services of the team
	OwnerTeamID string
	// Tier lists the services of the tier, 0 for all
	Tier      int
	Lifecycle string
	Label     string
	// Unowned lists the services that no team runs
	Unowned bool
}

// Normalize tidies and validates the filter
func (f *CatalogFilter) Normalize() error {
	f.Text = strings.TrimSpace(strings.ToValidUTF8(f.Text, ""))
	f.Label = strings.ToLower(strings.TrimSpace(strings.ToValidUTF8(f.Label, "")))
	if utf8.RuneCountInString(f.Text) > CatalogSearchMaxLength || utf8.RuneCountInString(f.Label) > CatalogServiceLabelMaxLength ||
		f.Tier < 0 || f.Tier > CatalogServiceMaxTier || (f.Lifecycle != "" && !slices.Contains(CatalogLifecycles, f.Lifecycle)) {
		return ErrCatalogServiceInvalid
	}

	return nil
}
