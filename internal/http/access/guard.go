// Package access holds the checks of who may make a request, shared by every feature's REST handlers.
package access

import (
	"context"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// APIKeyHeader is the request header an API key is sent in
const APIKeyHeader = "X-API-Key"

var validate = validator.New()

// Cookies reads who a request's cookies are for
type Cookies interface {
	ValidateUserCookie(w http.ResponseWriter, r *http.Request) (string, error)
	ValidateSessionCookie(w http.ResponseWriter, r *http.Request) (string, error)
}

// APIKeys finds the user of an API key
type APIKeys interface {
	GetAPIKeyUser(ctx context.Context, apiKey string) (*thunderdome.User, error)
}

// Sessions finds the user of a session
type Sessions interface {
	GetSessionUserByID(ctx context.Context, sessionID string) (*thunderdome.User, error)
}

// Users finds users
type Users interface {
	GetGuestUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
	GetUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// Organizations tells what a user is in an organization and its departments
type Organizations interface {
	DepartmentUserRole(ctx context.Context, userID string, orgID string, departmentID string) (string, string, error)
	OrganizationGetByID(ctx context.Context, orgID string) (*thunderdome.Organization, error)
	OrganizationIsSubscribed(ctx context.Context, orgID string) (bool, error)
	OrganizationPathExists(ctx context.Context, orgID string, departmentID string, teamID string) (bool, error)
	OrganizationUserRole(ctx context.Context, userID string, orgID string) (string, error)
}

// Teams tells what a user is in a team and the sessions it owns
type Teams interface {
	TeamIsSubscribed(ctx context.Context, teamID string) (bool, error)
	TeamUserRolesByUserID(ctx context.Context, userID string, teamID string) (*thunderdome.UserTeamRoleInfo, error)
	ViewerSessionScope(ctx context.Context, sessionType thunderdome.SessionType, sessionID string,
		userID string) (*thunderdome.SessionScope, error)
}

// Projects tells what a user is in a project
type Projects interface {
	IsProjectArchived(ctx context.Context, projectID string) (bool, error)
	IsUserProjectMember(ctx context.Context, userID, projectID string) (bool, string, error)
}

// Subscriptions tells what is paid for
type Subscriptions interface {
	CheckActiveSubscriber(ctx context.Context, userID string) error
	ProjectIsSubscribed(ctx context.Context, projectID string) (bool, error)
}

// Retros tells who may take part in a retro
type Retros interface {
	CanUserAccessRetro(ctx context.Context, retroID string, userID string) (bool, error)
}

// Storyboards tells who may take part in a storyboard
type Storyboards interface {
	CanUserAccessStoryboard(ctx context.Context, storyboardID string, userID string) (bool, error)
}

// Options are the settings the checks follow
type Options struct {
	ExternalAPIEnabled        bool
	ExternalAPIVerifyRequired bool
	SubscriptionsEnabled      bool
}

// Guard checks who may make a request. A check only needs the services it reads. The checks that wrap a handler are
// not inlined, so that each route doesn't copy them, which takes gigabytes to compile.
type Guard struct {
	Options       Options
	Logger        *otelzap.Logger
	Cookies       Cookies
	APIKeys       APIKeys
	Sessions      Sessions
	Users         Users
	Organizations Organizations
	Teams         Teams
	Projects      Projects
	Subscriptions Subscriptions
	Retros        Retros
	Storyboards   Storyboards
	// ProjectFailure writes the response matching a project data service error
	ProjectFailure func(w http.ResponseWriter, r *http.Request, action string, err error, fields ...zap.Field)
}
