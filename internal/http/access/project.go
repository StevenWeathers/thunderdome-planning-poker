package access

import (
	"context"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ConfirmProjectAccess rejects the request unless the session user may add content to every project,
// matching projectUserOnly. It writes the failure response.
func (g *Guard) ConfirmProjectAccess(w http.ResponseWriter, r *http.Request, projectIDs []string) bool {
	if len(projectIDs) == 0 {
		return true
	}

	ctx := r.Context()
	sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
	userType := ctx.Value(web.ContextKeyUserType).(string)

	for _, projectID := range projectIDs {
		if err := validate.Var(projectID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return false
		}

		standing, err := ProjectStandingOf(ctx, g.Projects, sessionUserID, userType, projectID)
		if err == nil && standing.Open && !standing.Edit {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrViewerReadOnly.Error()))
			return false
		}
		if err != nil || !standing.Open {
			g.Logger.Ctx(ctx).Warn("confirmProjectAccess denied", zap.Error(err),
				zap.String("project_id", projectID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "PROJECT_MEMBERSHIP_REQUIRED"))
			return false
		}
	}

	return true
}

// ProjectIsPaid reports whether the project gets the paid features: its owner is subscribed, or the instance doesn't
// use subscriptions
func (g *Guard) ProjectIsPaid(ctx context.Context, projectID string) (bool, error) {
	if !g.Options.SubscriptionsEnabled {
		return true, nil
	}

	return g.Subscriptions.ProjectIsSubscribed(ctx, projectID)
}

// ConfirmProjectSubscribed rejects what only a subscribed project may do, with bypass for global admins. It writes the
// failure response.
func (g *Guard) ConfirmProjectSubscribed(w http.ResponseWriter, r *http.Request, projectID string) bool {
	ctx := r.Context()
	if userType, _ := ctx.Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return true
	}

	paid, err := g.ProjectIsPaid(ctx, projectID)
	if err != nil {
		failure.Reporter{Logger: g.Logger}.Project(w, r, "check project subscription", err, zap.String("project_id", projectID))
		return false
	}
	if !paid {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
		return false
	}

	return true
}

// ProjectUserOnly validates that the request was made by a user of the project, viewers may only read
//
//go:noinline
func (g *Guard) ProjectUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return g.ProjectReaderOnly(func(w http.ResponseWriter, r *http.Request) {
		role, _ := r.Context().Value(web.ContextKeyUserProjectRole).(string)
		if !IsReadRequest(r) && role == thunderdome.EntityViewerUserType {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrViewerReadOnly.Error()))
			return
		}
		if !g.ConfirmProjectEditable(w, r) {
			return
		}

		h(w, r)
	})
}

// ConfirmProjectEditable rejects a request that changes something of a project that is archived, which is read only
// until it is restored. It writes the failure response.
func (g *Guard) ConfirmProjectEditable(w http.ResponseWriter, r *http.Request) bool {
	if IsReadRequest(r) {
		return true
	}

	archived, err := g.Projects.IsProjectArchived(r.Context(), r.PathValue("projectId"))
	if err != nil {
		failure.Reporter{Logger: g.Logger}.Project(w, r, "check project archived", err, zap.String("project_id", r.PathValue("projectId")))
		return false
	}
	if archived {
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrProjectArchived.Error()))
		return false
	}

	return true
}

// ProjectReaderOnly is projectUserOnly for requests viewers may make whatever their method: those that only read, and
// those that only change what the user follows
//
//go:noinline
func (g *Guard) ProjectReaderOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userType := ctx.Value(web.ContextKeyUserType).(string)
		projectID := r.PathValue("projectId")
		idErr := validate.Var(projectID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		userID := ctx.Value(web.ContextKeyUserID).(string)

		standing, err := ProjectStandingOf(ctx, g.Projects, userID, userType, projectID)
		if err != nil || !standing.Open {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "PROJECT_MEMBERSHIP_REQUIRED"))
			return
		}

		ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, standing.Role)
		h(w, r.WithContext(ctx))
	}
}

// ProjectAdminOnly validates that the request was made by an admin of the project, and that the project isn't archived
// where the request changes it
//
//go:noinline
func (g *Guard) ProjectAdminOnly(h http.HandlerFunc) http.HandlerFunc {
	return g.projectAdminAccess(h, false)
}

// ProjectAdminOnlyAnyState is projectAdminOnly for what is done to a project whether or not it is archived, which is
// archiving and restoring it
//
//go:noinline
func (g *Guard) ProjectAdminOnlyAnyState(h http.HandlerFunc) http.HandlerFunc {
	return g.projectAdminAccess(h, true)
}

//go:noinline
func (g *Guard) projectAdminAccess(h http.HandlerFunc, anyState bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userType := ctx.Value(web.ContextKeyUserType).(string)
		projectID := r.PathValue("projectId")
		idErr := validate.Var(projectID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		userID := ctx.Value(web.ContextKeyUserID).(string)

		standing, err := ProjectStandingOf(ctx, g.Projects, userID, userType, projectID)
		if err != nil || !standing.Open {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "PROJECT_MEMBERSHIP_REQUIRED"))
			return
		}
		if !standing.Admin {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "PROJECT_ADMIN_REQUIRED"))
			return
		}

		ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, standing.Role)
		r = r.WithContext(ctx)
		if !anyState && !g.ConfirmProjectEditable(w, r) {
			return
		}

		h(w, r)
	}
}

// ConfirmProjectChange is confirmProjectAccess for changing what one project already holds, which an archived project
// doesn't allow. It writes the failure response.
func (g *Guard) ConfirmProjectChange(w http.ResponseWriter, r *http.Request, projectID string) bool {
	if !g.ConfirmProjectAccess(w, r, []string{projectID}) {
		return false
	}

	archived, err := g.Projects.IsProjectArchived(r.Context(), projectID)
	if err != nil {
		failure.Reporter{Logger: g.Logger}.Project(w, r, "check project archived", err, zap.String("project_id", projectID))
		return false
	}
	if archived {
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrProjectArchived.Error()))
		return false
	}

	return true
}
