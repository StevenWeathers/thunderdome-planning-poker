package orgapi

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgcsv"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsProfileImport is the upload of a skill or certification records file, which may be larger than other requests
func IsProfileImport(r *http.Request, prefix string) bool {
	id, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/organizations/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	id, path, _ := strings.Cut(id, "/")

	return id != "" && (path == "skills/import" || path == "certification-records/import")
}

// profileImportFile reads the file of an import, responding with the failure when it can't be read
func (s *Service) profileImportFile(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, thunderdome.ProfileImportMaxBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, "REQUEST_TOO_LARGE"))
			return nil, false
		}
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return nil, false
	}

	return data, true
}

// withRowErrors adds the errors found before the rows reached the database, in the order of the file
func withRowErrors(result *thunderdome.ProfileImportResult, rows int, invalid []thunderdome.OrganizationImportError) {
	result.Rows = rows
	result.Errors = append(result.Errors, invalid...)
	slices.SortStableFunc(result.Errors, func(a, b thunderdome.OrganizationImportError) int { return a.Row - b.Row })
}

func (s *Service) csvFile(w http.ResponseWriter, r *http.Request, name string, write func(io.Writer) error) {
	var file bytes.Buffer
	if err := write(&file); err != nil {
		s.credentialFailure(w, r, "csvFile", err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	if _, err := w.Write(file.Bytes()); err != nil {
		s.Logger.Ctx(r.Context()).Warn("csvFile write error", zap.Error(err))
	}
}

// handleImportOrganizationSkills imports the skill catalog from a CSV file
//
//	@Summary		Import Skill Catalog
//	@Description	Adds the skills of a CSV file and moves those already there to the category given, all of them or
//	@Description	none. The body is the file, with the columns Name and Category. No one's skills are changed.
//	@Tags			organization
//	@Accept			text/csv
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			preview	query	bool	false	"report what the file would change without saving it"
//	@Param			file	body	string	true	"the CSV file"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.ProfileImportResult}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		413		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/import [post]
func (s *Service) handleImportOrganizationSkills() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		data, ok := s.profileImportFile(w, r)
		if !ok {
			return
		}
		rows, err := orgcsv.ParseSkills(data)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		valid := make([]thunderdome.SkillImportRow, 0, len(rows))
		invalid := make([]thunderdome.OrganizationImportError, 0)
		for _, row := range rows {
			var nameFits, categoryFits bool
			row.Name, nameFits = skillText(row.Name, thunderdome.OrganizationSkillNameMaxLength)
			row.Category, categoryFits = skillText(row.Category, thunderdome.OrganizationSkillCategoryMaxLength)
			switch {
			case row.Name == "":
				invalid = append(invalid, thunderdome.OrganizationImportError{Row: row.Row, Code: thunderdome.ImportMissingName})
			case !nameFits:
				invalid = append(invalid, thunderdome.OrganizationImportError{Row: row.Row, Code: thunderdome.ImportInvalidValue, Value: "Name"})
			case !categoryFits:
				invalid = append(invalid, thunderdome.OrganizationImportError{Row: row.Row, Code: thunderdome.ImportInvalidValue, Value: "Category"})
			default:
				valid = append(valid, row)
			}
		}

		// a file with any error saves nothing, the rest of it is still checked
		preview := r.URL.Query().Get("preview") == "true" || len(invalid) > 0
		result, err := s.CredentialDataSvc.OrganizationSkillImport(r.Context(), ids[0], valid, preview)
		if err != nil {
			s.credentialFailure(w, r, "handleImportOrganizationSkills", err)
			return
		}
		withRowErrors(result, len(rows), invalid)

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleExportOrganizationSkills exports the skill catalog as a CSV file
//
//	@Summary		Export Skill Catalog
//	@Description	the skills of the catalog that aren't waiting for approval, in the columns an import reads
//	@Tags			organization
//	@Produce		text/csv
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		{file}	file
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/export [get]
func (s *Service) handleExportOrganizationSkills() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		catalog, err := s.SkillDataSvc.OrganizationSkillCatalog(r.Context(), ids[0], requestActorID(r), access.IsGlobalAdmin(r))
		if err != nil {
			s.skillFailure(w, r, "handleExportOrganizationSkills", err)
			return
		}
		skills := slices.DeleteFunc(catalog.Skills, func(skill *thunderdome.OrganizationSkill) bool {
			return skill.Status == thunderdome.OrganizationSkillPending
		})

		s.csvFile(w, r, "skills.csv", func(file io.Writer) error { return orgcsv.WriteSkills(file, skills) })
	}
}

// validImportRecord cleans the record of a row, and gives the column that can't be used
func validImportRecord(input *thunderdome.MemberCredentialInput) string {
	var nameFits, issuerFits, numberFits, urlFits bool
	input.Name, nameFits = skillText(input.Name, thunderdome.CredentialNameMaxLength)
	input.Issuer, issuerFits = skillText(input.Issuer, thunderdome.CredentialNameMaxLength)
	input.CredentialNumber, numberFits = skillText(input.CredentialNumber, thunderdome.CredentialNameMaxLength)
	input.URL, urlFits = skillText(input.URL, thunderdome.CredentialURLMaxLength)

	switch {
	case input.Name == "" || !nameFits:
		return "Certification"
	case input.Kind != "" && !thunderdome.IsCredentialKind(input.Kind):
		return "Type"
	case !issuerFits:
		return "Issuer"
	case !numberFits:
		return "Credential ID"
	case !urlFits || !credentialLink(input.URL):
		return "Link"
	case !credentialDate(input.EarnedDate):
		return "Earned"
	case !credentialDate(input.ExpiryDate) ||
		(input.EarnedDate != "" && input.ExpiryDate != "" && input.ExpiryDate < input.EarnedDate):
		return "Expires"
	}

	return ""
}

// handleImportCredentialRecords imports certification records from a CSV file
//
//	@Summary		Import Certification Records
//	@Description	Adds the records of a CSV file as an admin adds them, all of them or none. The body is the file,
//	@Description	with the columns External ID, Email, Type, Certification, Issuer, Earned, Expires, Credential ID, Link
//	@Description	and Skills (separated by semicolons). Rows match on external ID, then email, dates are YYYY-MM-DD and
//	@Description	records already there are left as they are.
//	@Tags			organization
//	@Accept			text/csv
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			preview	query	bool	false	"report what the file would change without saving it"
//	@Param			file	body	string	true	"the CSV file"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.ProfileImportResult}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		413		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/certification-records/import [post]
func (s *Service) handleImportCredentialRecords() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		data, ok := s.profileImportFile(w, r)
		if !ok {
			return
		}
		rows, err := orgcsv.ParseCredentials(data)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		valid := make([]thunderdome.CredentialImportRow, 0, len(rows))
		invalid := make([]thunderdome.OrganizationImportError, 0)
		for _, row := range rows {
			column := validImportRecord(&row.Record)
			if column == "" && len(row.Skills) > thunderdome.CredentialMaxSkills {
				column = "Skills"
			}
			if column != "" {
				invalid = append(invalid, thunderdome.OrganizationImportError{Row: row.Row, Code: thunderdome.ImportInvalidValue, Value: column})
				continue
			}
			valid = append(valid, row)
		}

		preview := r.URL.Query().Get("preview") == "true" || len(invalid) > 0
		result, err := s.CredentialDataSvc.OrganizationCredentialImport(
			r.Context(), requestActorID(r), ids[0], valid, preview)
		if err != nil {
			s.credentialFailure(w, r, "handleImportCredentialRecords", err)
			return
		}
		withRowErrors(result, len(rows), invalid)

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleExportCredentialRecords exports certification records as a CSV file
//
//	@Summary		Export Certification Records
//	@Description	every record shared with admins, in the columns an import reads
//	@Tags			organization
//	@Produce		text/csv
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		{file}	file
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/certification-records/export [get]
func (s *Service) handleExportCredentialRecords() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		records, err := s.CredentialDataSvc.OrganizationCredentialExport(r.Context(), ids[0])
		if err != nil {
			s.credentialFailure(w, r, "handleExportCredentialRecords", err)
			return
		}

		s.csvFile(w, r, "certifications.csv", func(file io.Writer) error { return orgcsv.WriteCredentials(file, records) })
	}
}

// handleGetExpiringCredentials lists the records that have expired or soon will
//
//	@Summary		Get Expiring Certifications
//	@Description	records shared with admins that have expired or expire within 60 days, the earliest first
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			status	query	string	false	"only those expired or expiring"	Enums(expired, expiring)
//	@Param			limit	query	int		false	"most records to return, 20 by default and 100 at most"
//	@Param			offset	query	int		false	"records to skip"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.ExpiringCredential}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/certification-records/expiring [get]
func (s *Service) handleGetExpiringCredentials() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		status := r.URL.Query().Get("status")
		if status != "" && status != "expired" && status != "expiring" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_STATUS"))
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, 100)
		records, total, err := s.CredentialDataSvc.OrganizationCredentialsExpiring(r.Context(), ids[0], status, limit, offset)
		if err != nil {
			s.credentialFailure(w, r, "handleGetExpiringCredentials", err)
			return
		}

		web.Success(w, http.StatusOK, records, &web.Pagination{Count: total, Limit: limit, Offset: offset})
	}
}
