package thunderdome

import (
	"time"
)

// Organization can be a company
type Organization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Color is the color of the tile shown beside the name, one of the label colors
	Color string `json:"color"`
	// LogoVersion is when the logo was uploaded in milliseconds, 0 when there is none
	LogoVersion int64     `json:"logoVersion"`
	Subscribed  *bool     `json:"subscribed,omitempty"`
	CreatedDate time.Time `json:"createdDate"`
	UpdatedDate time.Time `json:"updatedDate"`
}

type UserOrganization struct {
	Organization
	Role string `json:"role"`
}

type UserDepartment struct {
	Department
	Role string `json:"role"`
}

type OrganizationUser struct {
	// DisabledHere is set when they are disabled at this level, rather than only above it
	DisabledHere bool   `json:"disabledHere,omitempty"`
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
	Title        string `json:"title,omitempty"`
	Notes        string `json:"notes,omitempty"`
	// Disabled is set while the person is disabled here
	Disabled bool `json:"disabled,omitempty"`
}

type OrganizationUserInvite struct {
	InviteID         string    `json:"invite_id"`
	OrganizationID   string    `json:"organization_id"`
	OrganizationName string    `json:"organization_name"`
	Email            string    `json:"email"`
	Role             string    `json:"role"`
	CreatedDate      time.Time `json:"created_date"`
	ExpireDate       time.Time `json:"expire_date"`
	// Expired invites can no longer be accepted until an organization admin resends them
	Expired bool `json:"expired"`
}

type Department struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Color is the color of the tile shown beside the name, one of the label colors
	Color string `json:"color"`
	// LogoVersion is when the logo was uploaded in milliseconds, 0 when there is none
	LogoVersion    int64     `json:"logoVersion"`
	OrganizationID string    `json:"organization_id"`
	CreatedDate    time.Time `json:"createdDate"`
	UpdatedDate    time.Time `json:"updatedDate"`
}

type DepartmentUser struct {
	// DisabledHere is set when they are disabled at this level, rather than only above it
	DisabledHere         bool   `json:"disabledHere,omitempty"`
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Role                 string `json:"role"`
	Avatar               string `json:"avatar"`
	GravatarHash         string `json:"gravatarHash"`
	PictureURL           string `json:"pictureUrl"`
	Title                string `json:"title,omitempty"`
	Notes                string `json:"notes,omitempty"`
	InheritedTitle       string `json:"inheritedTitle,omitempty"`
	InheritedTitleSource string `json:"inheritedTitleSource,omitempty"`
	// Disabled is set while the person is disabled here
	Disabled bool `json:"disabled,omitempty"`
}

type DepartmentUserInvite struct {
	InviteID       string    `json:"invite_id"`
	DepartmentID   string    `json:"department_id"`
	DepartmentName string    `json:"department_name"`
	Email          string    `json:"email"`
	Role           string    `json:"role"`
	CreatedDate    time.Time `json:"created_date"`
	ExpireDate     time.Time `json:"expire_date"`
	// Expired invites can no longer be accepted until a department admin resends them
	Expired bool `json:"expired"`
}

// OrganizationMetrics represents the metrics for a single organization
type OrganizationMetrics struct {
	OrganizationID       string `json:"organization_id"`
	OrganizationName     string `json:"organization_name"`
	DepartmentCount      int    `json:"department_count"`
	TeamCount            int    `json:"team_count"`
	RetroCount           int    `json:"retro_count"`
	PokerCount           int    `json:"poker_count"`
	StoryboardCount      int    `json:"storyboard_count"`
	TeamCheckinCount     int    `json:"team_checkin_count"`
	UserCount            int    `json:"user_count"`
	EstimationScaleCount int    `json:"estimation_scale_count"`
	RetroTemplateCount   int    `json:"retro_template_count"`
	// ProjectCount leaves out archived projects
	ProjectCount int `json:"project_count"`
	// the recent counts are of what was started, or checked in, in the last 30 days
	RecentPokerCount       int `json:"recent_poker_count"`
	RecentRetroCount       int `json:"recent_retro_count"`
	RecentStoryboardCount  int `json:"recent_storyboard_count"`
	RecentTeamCheckinCount int `json:"recent_team_checkin_count"`
}
