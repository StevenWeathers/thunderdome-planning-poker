// Package diagramapi holds the REST handlers of the diagrams of projects, teams, departments and organizations.
package diagramapi

import (
	"context"
	"net/http"
	"net/netip"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var validate = validator.New()

// Owners says what a diagram's owner gets and who may draw for one
type Owners interface {
	// Paid is whether the owner gets the paid features, orgID being that of the organization it is in
	Paid(ctx context.Context, scope thunderdome.DiagramScope, orgID string) (bool, error)
	// Mentionable are the people a comment on one of the owner's diagrams can mention
	Mentionable(ctx context.Context, scope thunderdome.DiagramScope) ([]*thunderdome.WikiMentionable, error)
	// Targets are the owners the user knows of, CanDraw saying whether they may draw for one
	Targets(ctx context.Context, userID string) ([]*thunderdome.DiagramTarget, error)
	CanDraw(ctx context.Context, userID string, userType string, target thunderdome.DiagramTarget) bool
}

// Images keeps the pictures of an owner's diagrams, with the rest of its images and within the same allowance
type Images interface {
	// Add stores a picture, orgID being that of the request's path where it has one
	Add(ctx context.Context, scope thunderdome.DiagramScope, orgID string, userID string,
		image thunderdome.ProjectImage) (string, error)
	Get(ctx context.Context, scope thunderdome.DiagramScope, imageID string) (*thunderdome.ProjectImage, error)
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request, needed to register routes
	Guard          *access.Guard
	Logger         *otelzap.Logger
	DiagramDataSvc DiagramDataSvc
	// DiagramLive is left out where diagrams are not worked on together, as in tests
	DiagramLive DiagramReloader
	// Images is left out where diagrams hold no pictures, as in tests
	Images Images
	// Owners is left out where diagrams aren't cloned or moved to another owner, as in tests
	Owners Owners
	// ImageUploads is off where the instance takes no pictures, those already there still being shown
	ImageUploads bool
	// PublicLinks is whether diagrams can be given view only links that are read without signing in
	PublicLinks bool
	// TrustedProxies are those whose word is taken for who is reading a public link
	TrustedProxies []netip.Prefix
	// ShareLimiters bound the public reads of shared diagrams, see NewSharedDiagramLimiters
	ShareLimiters *SharedDiagramLimiters
}

// ownerScope is the owner named by a part of the path
func ownerScope(pathName string, id string) thunderdome.DiagramScope {
	switch pathName {
	case "projectId":
		return thunderdome.DiagramScope{ProjectID: id}
	case "teamId":
		return thunderdome.DiagramScope{TeamID: id}
	case "departmentId":
		return thunderdome.DiagramScope{DepartmentID: id}
	default:
		return thunderdome.DiagramScope{OrganizationID: id}
	}
}

// ownerAdmin reports whether the request is by an admin of what owns the diagram, or of something above it, as the
// route's checks found
func ownerAdmin(r *http.Request, pathName string) bool {
	if access.IsGlobalAdmin(r) {
		return true
	}
	isAdmin := func(key any) bool {
		role, _ := r.Context().Value(key).(string)

		return role == thunderdome.AdminUserType
	}

	switch pathName {
	case "projectId":
		return access.IsProjectAdmin(r)
	case "teamId":
		roles, ok := r.Context().Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)
		if !ok {
			return false
		}
		for _, role := range []*string{roles.TeamRole, roles.DepartmentRole, roles.OrganizationRole} {
			if role != nil && *role == thunderdome.AdminUserType {
				return true
			}
		}

		return false
	case "departmentId":
		return isAdmin(web.ContextKeyDepartmentRole) || isAdmin(web.ContextKeyOrgRole)
	default:
		return isAdmin(web.ContextKeyOrgRole)
	}
}

func userID(r *http.Request) string {
	id, _ := r.Context().Value(web.ContextKeyUserID).(string)

	return id
}

func sessionUserID(r *http.Request) string {
	return userID(r)
}

func userType(r *http.Request) string {
	found, _ := r.Context().Value(web.ContextKeyUserType).(string)

	return found
}

// markDeletable says which diagrams the request's user may delete and move: all for an owner's admins, and for an owner
// other than a project those they made
func markDeletable(r *http.Request, pathName string, diagrams ...*thunderdome.Diagram) {
	admin := ownerAdmin(r, pathName)
	for _, diagram := range diagrams {
		diagram.CanDelete = admin || (pathName != "projectId" && diagram.CreatedBy == userID(r))
	}
}

// confirmOwn lets through those who may delete and move the diagram. It writes the failure response. A project's
// routes are for its admins alone, which their checks see to.
func (s *Service) confirmOwn(w http.ResponseWriter, r *http.Request, pathName string, scope thunderdome.DiagramScope,
	diagramID string,
) bool {
	if pathName == "projectId" || ownerAdmin(r, pathName) {
		return true
	}
	diagram, err := s.DiagramDataSvc.GetDiagram(r.Context(), scope, diagramID)
	if err != nil {
		s.diagramFailure(w, r, "get diagram", err)
		return false
	}
	if diagram.CreatedBy != userID(r) {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrDiagramDeleteForbidden.Error()))
		return false
	}

	return true
}

// paid reports whether the request may use the paid features of an owner other than a project, as global admins always
// may
func (s *Service) paid(r *http.Request, scope thunderdome.DiagramScope) (bool, error) {
	if scope.ProjectID != "" {
		return s.Guard.ProjectIsPaid(r.Context(), scope.ProjectID)
	}
	if userType(r) == thunderdome.AdminUserType || s.Owners == nil {
		return true, nil
	}

	return s.Owners.Paid(r.Context(), scope, r.PathValue("orgId"))
}

// confirmPaid lets through requests for a paid feature of the owner. It writes the failure response.
func (s *Service) confirmPaid(w http.ResponseWriter, r *http.Request, scope thunderdome.DiagramScope) bool {
	if scope.ProjectID != "" {
		return s.Guard.ConfirmProjectSubscribed(w, r, scope.ProjectID)
	}
	paid, err := s.paid(r, scope)
	if err != nil {
		s.diagramFailure(w, r, "check diagram owner subscription", err)
		return false
	}
	if !paid {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "SUBSCRIPTION_REQUIRED"))
	}

	return paid
}
