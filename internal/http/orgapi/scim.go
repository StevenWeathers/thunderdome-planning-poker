package orgapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// SCIMGuard refuses changes to what an organization's identity provider keeps of its members
type SCIMGuard interface {
	RefuseTitleChange(ctx context.Context, orgID string, userID string, title string) error
	RefuseDepartmentRemove(ctx context.Context, orgID string, departmentID string, userID string) error
	RefusePrimaryLead(ctx context.Context, orgID string, userIDs []string, leadID string) error
	RefuseLinkEnd(ctx context.Context, orgID string, linkID string) error
	RefuseLinkPrimary(ctx context.Context, orgID string, linkID string) error
}

// scimAllows reports whether the change may be made, and otherwise writes why not
func (s *Service) scimAllows(w http.ResponseWriter, r *http.Request, check func(SCIMGuard) error) bool {
	if s.SCIMGuard == nil {
		return true
	}
	err := check(s.SCIMGuard)
	switch {
	case err == nil:
		return true
	case errors.Is(err, thunderdome.ErrSCIMManagedField):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrSCIMManagedField.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error("scim managed field check error", zap.Error(err),
			zap.String("organization_id", r.PathValue("orgId")))
		web.Failure(w, http.StatusInternalServerError, err)
	}

	return false
}
