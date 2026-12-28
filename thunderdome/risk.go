package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	// RiskTitleMaxLength is the longest title of a risk
	RiskTitleMaxLength = 200
	// RiskTextMaxLength is the longest description or mitigation plan of a risk
	RiskTextMaxLength = 4000
	// RisksMax is the most risks one project, team, department or organization registers
	RisksMax = 1000
	// RiskItemsMax is the most work items one risk links
	RiskItemsMax = 100
	// RiskRatingMax is the highest likelihood or impact, the lowest being 1
	RiskRatingMax = 5
)

// How a risk is answered
const (
	RiskResponseAvoid    = "avoid"
	RiskResponseMitigate = "mitigate"
	RiskResponseTransfer = "transfer"
	RiskResponseAccept   = "accept"
)

var riskResponses = []string{RiskResponseAvoid, RiskResponseMitigate, RiskResponseTransfer, RiskResponseAccept}

// The bands a risk's score, its likelihood times its impact, falls in
const (
	RiskBandLow    = "low"
	RiskBandMedium = "medium"
	RiskBandHigh   = "high"
)

// Which risks a list holds
const (
	RiskStateOpen   = "open"
	RiskStateClosed = "closed"
	RiskStateAll    = "all"
)

var (
	// ErrRiskNotFound is a risk that isn't registered where it is looked for
	ErrRiskNotFound = errors.New("RISK_NOT_FOUND")
	// ErrRiskInvalid is a risk missing what it needs, or with more than it may hold
	ErrRiskInvalid = errors.New("RISK_INVALID")
	// ErrRiskOwnerInvalid is an owner who isn't a member there, or only views
	ErrRiskOwnerInvalid = errors.New("RISK_OWNER_INVALID")
	// ErrRiskForbidden is a change to a risk by someone who may not make it
	ErrRiskForbidden = errors.New("RISK_FORBIDDEN")
	// ErrRiskItemInvalid is a work item the risk may not link
	ErrRiskItemInvalid = errors.New("RISK_ITEM_INVALID")
	// ErrRiskLimitReached is a risk more than an owner registers
	ErrRiskLimitReached = errors.New("RISK_LIMIT_REACHED")
	// ErrRiskLinkInvalid is a risk, or what to tie one to, that may not be tied
	ErrRiskLinkInvalid = errors.New("RISK_LINK_INVALID")
	// ErrRiskOriginInvalid is an item that isn't in a session the person can open
	ErrRiskOriginInvalid = errors.New("RISK_ORIGIN_INVALID")
	// ErrRiskMoveInvalid is a move to where the risk already is, outside its organization or to what takes no changes
	ErrRiskMoveInvalid = errors.New("RISK_MOVE_INVALID")
)

// RiskBand is the band of a likelihood and impact
func RiskBand(likelihood int, impact int) string {
	switch score := likelihood * impact; {
	case score >= 15:
		return RiskBandHigh
	case score >= 5:
		return RiskBandMedium
	default:
		return RiskBandLow
	}
}

// The kinds of thing that register risks
const (
	RiskScopeOrganization = "organization"
	RiskScopeDepartment   = "department"
	RiskScopeTeam         = "team"
	RiskScopeProject      = "project"
)

// RiskFilter picks the risks of a list
type RiskFilter struct {
	// State is open, closed or all
	State string
	// Projects is whether the instance has Projects, whose risks then roll up
	Projects bool
}

// RiskSource is where a risk is registered, or where one may be moved to
type RiskSource struct {
	// Kind is organization, department, team or project
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Name string `json:"name"`
	// OrganizationID and DepartmentID are what a department or team is in
	OrganizationID string `json:"organizationId,omitempty"`
	DepartmentID   string `json:"departmentId,omitempty"`
	// LinksRemoved is how many linked work items moving there would remove
	LinksRemoved int `json:"linksRemoved,omitempty"`
	// LabelsRemoved is how many of its labels moving there would remove
	LabelsRemoved int `json:"labelsRemoved,omitempty"`
	// InitiativesRemoved is how many of its initiative links moving there would remove
	InitiativesRemoved int `json:"initiativesRemoved,omitempty"`
} //	@name	thunderdome.RiskSource

// RiskItem is a work item that reduces a risk
type RiskItem struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	Title     string `json:"title"`
	Project   string `json:"project"`
	ProjectID string `json:"projectId"`
} //	@name	thunderdome.RiskItem

// RiskItems is the work items a risk links that the person asking can open
type RiskItems struct {
	Items []*RiskItem `json:"items"`
	// HiddenCount is how many more it links
	HiddenCount int `json:"hiddenCount"`
	// CanLink is whether the person asking may link and unlink
	CanLink bool `json:"canLink"`
} //	@name	thunderdome.RiskItems

// RiskScope is what registers a risk: one of a project, team, department or organization
type RiskScope struct {
	OrganizationID string
	DepartmentID   string
	TeamID         string
	ProjectID      string
}

// RiskActor is the person asking, and what they are where the risk is registered
type RiskActor struct {
	UserID string
	// Admin is an admin of the scope, or of what is above it
	Admin bool
	// Writer is anyone there who is not only a viewer
	Writer bool
	// Global is an application admin, who can read everything that rolls up
	Global bool
}

// MayManage reports whether the actor may register risks in the scope, and edit, close and reopen any of them: any writer
// of a team or project, only admins of an organization or department
func (a RiskActor) MayManage(scope RiskScope) bool {
	if !a.Writer {
		return false
	}

	return a.Admin || scope.TeamID != "" || scope.ProjectID != ""
}

// RiskInput is what a person writes about a risk
type RiskInput struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	Likelihood     int    `json:"likelihood"`
	Impact         int    `json:"impact"`
	Response       string `json:"response"`
	MitigationPlan string `json:"mitigationPlan"`
	// OwnerID is empty for a risk no one owns
	OwnerID string `json:"ownerId"`
	// ReviewDate is a YYYY-MM-DD day, or empty
	ReviewDate string `json:"reviewDate"`
	// LabelIDs are the labels of the risk. Left out, a saved risk keeps those it has.
	LabelIDs []string `json:"labelIds,omitempty"`
	// Origin is the retro item or storyboard story a new risk comes from, only read when creating
	Origin *RiskOriginInput `json:"origin,omitempty"`
} //	@name	thunderdome.RiskInput

// Normalize trims what was written and checks it
func (i *RiskInput) Normalize() error {
	i.Title = strings.TrimSpace(i.Title)
	i.Description = strings.TrimSpace(i.Description)
	i.MitigationPlan = strings.TrimSpace(i.MitigationPlan)
	i.OwnerID = strings.ToLower(strings.TrimSpace(i.OwnerID))
	i.ReviewDate = strings.TrimSpace(i.ReviewDate)

	rating := func(value int) bool { return value >= 1 && value <= RiskRatingMax }
	if i.Title == "" || utf8.RuneCountInString(i.Title) > RiskTitleMaxLength ||
		utf8.RuneCountInString(i.Description) > RiskTextMaxLength ||
		utf8.RuneCountInString(i.MitigationPlan) > RiskTextMaxLength ||
		!rating(i.Likelihood) || !rating(i.Impact) ||
		(i.Response != "" && !slices.Contains(riskResponses, i.Response)) {
		return ErrRiskInvalid
	}
	if i.LabelIDs != nil {
		ids := make([]string, 0, len(i.LabelIDs))
		for _, id := range i.LabelIDs {
			ids = append(ids, strings.ToLower(strings.TrimSpace(id)))
		}
		slices.Sort(ids)
		i.LabelIDs = slices.Compact(ids)
		if len(i.LabelIDs) > RiskLabelsPerRiskMax {
			return ErrRiskLabelInvalid
		}
	}
	if i.ReviewDate != "" {
		if _, err := time.Parse(time.DateOnly, i.ReviewDate); err != nil {
			return ErrRiskInvalid
		}
	}

	return nil
}

// The kinds of session a risk may be raised in
const (
	RiskOriginRetro      = "retro"
	RiskOriginStoryboard = "storyboard"
)

// RiskOriginInput is the retro item or storyboard story a risk is raised from
type RiskOriginInput struct {
	// Type is retro or storyboard
	Type      string `json:"type"`
	SessionID string `json:"sessionId"`
	// ItemID is the retro item or storyboard story
	ItemID string `json:"itemId"`
} //	@name	thunderdome.RiskOriginInput

// RiskOrigin is where a risk came from, as told to someone who can open it
type RiskOrigin struct {
	// Type is retro or storyboard
	Type string `json:"type"`
	// Name is that of the retro or storyboard
	Name string `json:"name"`
	// Path is where it is in the app
	Path string `json:"path"`
} //	@name	thunderdome.RiskOrigin

// Risk is something that might go wrong, as registered
type Risk struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organizationId,omitempty"`
	DepartmentID   string `json:"departmentId,omitempty"`
	TeamID         string `json:"teamId,omitempty"`
	ProjectID      string `json:"projectId,omitempty"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Likelihood     int    `json:"likelihood"`
	Impact         int    `json:"impact"`
	// Score is the likelihood times the impact
	Score          int    `json:"score"`
	Band           string `json:"band"`
	Response       string `json:"response"`
	MitigationPlan string `json:"mitigationPlan"`
	OwnerID        string `json:"ownerId"`
	OwnerName      string `json:"ownerName"`
	// OwnerHasAccess is false for an owner who has since left, been disabled or become a viewer
	OwnerHasAccess bool       `json:"ownerHasAccess"`
	ReviewDate     string     `json:"reviewDate"`
	ClosedAt       *time.Time `json:"closedAt"`
	ClosedByName   string     `json:"closedByName"`
	CreatedBy      string     `json:"createdBy"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	// CanEdit is whether the person asking may edit and close it, CanReopen and CanDelete the rest
	CanEdit   bool `json:"canEdit"`
	CanReopen bool `json:"canReopen"`
	CanDelete bool `json:"canDelete"`
	CanMove   bool `json:"canMove"`
	// Source is where it is registered. A risk rolled up from below the scope listing it is changed there.
	Source   RiskSource `json:"source"`
	RolledUp bool       `json:"rolledUp"`
	// Watching is whether the person asking is told of changes to it
	Watching bool `json:"watching"`
	// Labels are its themes, by name
	Labels []*RiskLabel `json:"labels"`
} //	@name	thunderdome.Risk

// RiskList is the risks of a scope, highest score first
type RiskList struct {
	Risks []*Risk `json:"risks"`
	// CanAdd is whether the person asking may register another
	CanAdd bool `json:"canAdd"`
	// CanManageLabels is whether they may change the register's own labels
	CanManageLabels bool `json:"canManageLabels"`
} //	@name	thunderdome.RiskList

// RiskRating is a likelihood and impact a risk has had
type RiskRating struct {
	Likelihood int    `json:"likelihood"`
	Impact     int    `json:"impact"`
	Score      int    `json:"score"`
	Band       string `json:"band"`
	// UserName is who set it, empty for the rating a risk had when history began and for those since deleted
	UserName  string    `json:"userName"`
	CreatedAt time.Time `json:"createdAt"`
} //	@name	thunderdome.RiskRating

// RisksPerUpdateMax is how many risks an At risk update may name
const RisksPerUpdateMax = 20

// updateRisks tidies the risks named by an update, which only an At risk one keeps
func updateRisks(atRisk bool, ids []string) ([]string, error) {
	if !atRisk {
		return nil, nil
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) > RisksPerUpdateMax {
		return nil, ErrRiskLinkInvalid
	}
	for _, id := range ids {
		if _, err := uuid.Parse(id); err != nil {
			return nil, ErrRiskLinkInvalid
		}
	}

	return ids, nil
}

// RiskRef is a risk as told of on what it is tied to
type RiskRef struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Likelihood int        `json:"likelihood"`
	Impact     int        `json:"impact"`
	Score      int        `json:"score"`
	Band       string     `json:"band"`
	Closed     bool       `json:"closed"`
	Source     RiskSource `json:"source"`
} //	@name	thunderdome.RiskRef

// RiskInitiative is an initiative a risk is linked to
type RiskInitiative struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	// the scope that owns it, to link to it
	TeamID         string `json:"teamId,omitempty"`
	DepartmentID   string `json:"departmentId,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
} //	@name	thunderdome.RiskInitiative

// RiskInitiatives is the initiatives a risk is linked to that the person asking can view
type RiskInitiatives struct {
	Items []*RiskInitiative `json:"items"`
	// HiddenCount is how many more it is linked to
	HiddenCount int `json:"hiddenCount"`
	// CanLink is whether the person asking may link and unlink
	CanLink bool `json:"canLink"`
} //	@name	thunderdome.RiskInitiatives

// RiskOwner is someone who may own a risk
type RiskOwner struct {
	ID   string `json:"id"`
	Name string `json:"name"`
} //	@name	thunderdome.RiskOwner
