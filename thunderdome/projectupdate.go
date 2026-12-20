package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ProjectUpdateMaxLength is the longest note of a project status update
	ProjectUpdateMaxLength = 2000
	// ProjectUpdatesLimit is the most status updates listed for a project
	ProjectUpdatesLimit = 50
	// TroubledProjectsLimit is the most projects in trouble listed for an organization
	TroubledProjectsLimit = 50
)

var (
	// ErrProjectUpdateInvalid is returned when a status update has no valid health, or a note that is too long
	ErrProjectUpdateInvalid = errors.New("PROJECT_UPDATE_INVALID")
	// ErrProjectUpdateNotFound is returned when the project has no such status update
	ErrProjectUpdateNotFound = errors.New("PROJECT_UPDATE_NOT_FOUND")
)

// ProjectUpdateInput is a status update to post on a project
type ProjectUpdateInput struct {
	Health string
	Body   string
}

// Normalize tidies and validates the values
func (p *ProjectUpdateInput) Normalize() error {
	p.Body = strings.TrimSpace(strings.ToValidUTF8(p.Body, ""))
	if !ValidHealth(p.Health) || utf8.RuneCountInString(p.Body) > ProjectUpdateMaxLength {
		return ErrProjectUpdateInvalid
	}

	return nil
}

// ProjectUpdate is how a project was going when someone posted it. Its health is one of the roadmap healths.
type ProjectUpdate struct {
	ID         string    `json:"id"`
	Health     string    `json:"health"`
	Body       string    `json:"body"`
	AuthorName string    `json:"authorName"`
	CreatedAt  time.Time `json:"createdAt"`
}

// TroubledProject is a project whose latest status update says it is at risk or off track
type TroubledProject struct {
	ID          string `json:"id"`
	ProjectKey  string `json:"projectKey"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	LogoVersion int64  `json:"logoVersion"`
	Health      string `json:"health"`
	// HealthDate is when the update giving the health was posted
	HealthDate time.Time `json:"healthDate"`
}
