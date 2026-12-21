package orgapi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgcsv"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsReportingImport is the upload of a reporting lines file, which may be larger than other requests
func IsReportingImport(r *http.Request, prefix string) bool {
	return r.Method == http.MethodPost && reportingImportPath(r.URL.Path, prefix)
}

func reportingImportPath(path string, prefix string) bool {
	id, ok := strings.CutPrefix(path, prefix+"/api/organizations/")
	id, found := strings.CutSuffix(id, "/reporting-links/import")

	return ok && found && !strings.Contains(id, "/")
}

// handleOrganizationReportingImport imports roles and reporting lines from a CSV file
//
//	@Summary		Import Organization Reporting Lines
//	@Description	Adds the roles and reporting links of a CSV file, all of them or none, and removes nothing. The body
//	@Description	is the file, with the columns Email, Roles (separated by semicolons), Lead email, Lead role, Primary,
//	@Description	External ID and one for each contact field. Rows match on external ID, then email.
//	@Tags			organization
//	@Accept			text/csv
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			preview	query	bool	false	"report what the file would change without saving it"
//	@Param			file	body	string	true	"the CSV file"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrganizationImportResult}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		413		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/reporting-links/import [post]
func (s *Service) handleOrganizationReportingImport() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, thunderdome.OrganizationReportingImportMaxBytes))
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, "REQUEST_TOO_LARGE"))
				return
			}
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		rows, err := orgcsv.Parse(data)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		result, err := s.OrganizationRoleDataSvc.OrganizationReportingImport(
			r.Context(), requestActorID(r), ids[0], rows, r.URL.Query().Get("preview") == "true")
		if err != nil {
			s.organizationReportingFailure(w, r, "handleOrganizationReportingImport", err)
			return
		}

		// what the organization's identity provider keeps is put back over the file's
		if result.Applied && s.SCIMReconcile != nil {
			s.SCIMReconcile(context.WithoutCancel(r.Context()), ids[0])
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleOrganizationReportingExport exports roles and reporting lines as a CSV file
//
//	@Summary		Export Organization Reporting Lines
//	@Description	Every member with an email or external ID, one row for each of their leads, in the columns an import reads
//	@Tags			organization
//	@Produce		text/csv
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		{file}	file
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/reporting-links/export [get]
func (s *Service) handleOrganizationReportingExport() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		fields, rows, err := s.OrganizationRoleDataSvc.OrganizationReportingExport(r.Context(), ids[0])
		if err != nil {
			s.organizationReportingFailure(w, r, "handleOrganizationReportingExport", err)
			return
		}
		var file bytes.Buffer
		if err := orgcsv.Write(&file, fields, rows); err != nil {
			s.organizationReportingFailure(w, r, "handleOrganizationReportingExport", err)
			return
		}

		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="reporting-lines.csv"`)
		if _, err := w.Write(file.Bytes()); err != nil {
			s.Logger.Ctx(r.Context()).Warn("handleOrganizationReportingExport write error", zap.Error(err))
		}
	}
}

// handleGetOrganizationReportingSuggestions suggests reporting lines from team admins
//
//	@Summary		Get Organization Reporting Suggestions
//	@Description	Team admins could lead the other members of their teams who have no primary lead yet
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.OrganizationReportingSuggestion}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/reporting-links/suggestions [get]
func (s *Service) handleGetOrganizationReportingSuggestions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		suggestions, err := s.OrganizationRoleDataSvc.OrganizationReportingSuggestions(r.Context(), ids[0])
		if err != nil {
			s.organizationReportingFailure(w, r, "handleGetOrganizationReportingSuggestions", err)
			return
		}

		web.Success(w, http.StatusOK, suggestions, nil)
	}
}
