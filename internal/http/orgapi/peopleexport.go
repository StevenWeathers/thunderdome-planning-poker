package orgapi

import (
	"bytes"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgcsv"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleExportOrganizationPeople exports who is in an organization and where they sit as a zip of CSV files
//
//	@Summary		Export Organization People
//	@Description	A zip of CSV files with the user ID, email and external ID of each person in every one: members,
//	@Description	teams (department and team memberships), reporting-lines, skills and certifications. It holds what
//	@Description	organization admins see in the app, contact details members hide included, and can't be imported.
//	@Description	The files and columns of roles and reporting lines are left out while organization structure is off,
//	@Description	and those of profiles, skills and certifications while profiles are off.
//	@Tags			organization
//	@Produce		application/zip
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		{file}	file
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		429		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/people/export [get]
func (s *Service) handleExportOrganizationPeople() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		ctx := r.Context()
		organizationID := ids[0]
		fail := func(err error) {
			s.Logger.Ctx(ctx).Error("handleExportOrganizationPeople error", zap.Error(err),
				zap.String("organizationId", organizationID), zap.String("userId", requestActorID(r)))
			web.Failure(w, http.StatusInternalServerError, err)
		}

		// building one reads everyone, so an organization has one at a time
		if _, busy := s.exportingPeople.LoadOrStore(organizationID, struct{}{}); busy {
			web.Failure(w, http.StatusTooManyRequests,
				web.Errorf(web.ECONFLICT, thunderdome.ErrOrganizationExportBusy.Error()))
			return
		}
		var file bytes.Buffer
		err := func() error {
			defer s.exportingPeople.Delete(organizationID)
			people, err := s.DirectoryDataSvc.OrganizationPeopleExport(ctx, organizationID)
			if err != nil {
				return err
			}
			return orgcsv.WritePeople(&file, people)
		}()
		if errors.Is(err, thunderdome.ErrOrganizationNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
			return
		} else if err != nil {
			fail(err)
			return
		}
		s.Logger.Ctx(ctx).Info("organization people exported",
			zap.String("organizationId", organizationID), zap.String("userId", requestActorID(r)))

		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="organization-people.zip"`)
		if _, err := w.Write(file.Bytes()); err != nil {
			s.Logger.Ctx(ctx).Warn("handleExportOrganizationPeople write error", zap.Error(err))
		}
	}
}
