package riskapi

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgcsv"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsImport reports whether a request uploads risks to import, whose handler limits the file's size itself
func IsImport(r *http.Request, prefix string) bool {
	return r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, prefix+"/api/") &&
		strings.HasSuffix(r.URL.Path, "/risks/import")
}

// importMaxBytes is room for a full register of long risks
const importMaxBytes = 2 << 20

// handleWatch starts or stops telling the caller of changes to a risk
//
//	@Summary		Watch Risk
//	@Description	be told of comments on a risk, rating changes, closing and reopening. Anyone who can view it may.
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/watch [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/watch [put]
//	@Router			/teams/{teamId}/risks/{riskId}/watch [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/watch [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/watch [put]
//	@Router			/projects/{projectId}/risks/{riskId}/watch [put]
//	@Router			/organizations/{orgId}/risks/{riskId}/watch [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/watch [delete]
//	@Router			/teams/{teamId}/risks/{riskId}/watch [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/watch [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/watch [delete]
//	@Router			/projects/{projectId}/risks/{riskId}/watch [delete]
func (s *Service) handleWatch(pathName string, watching bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		if err := s.RiskDataSvc.SetRiskWatch(r.Context(), owner, actor(r, pathName), id, watching); err != nil {
			s.failure(w, r, "set risk watch", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleOrigin gets where a risk came from
//
//	@Summary		Get Risk Origin
//	@Description	get the retro or storyboard a risk was raised in, null when there is none or the caller can't open it
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.RiskOrigin}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/origin [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/origin [get]
//	@Router			/teams/{teamId}/risks/{riskId}/origin [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/origin [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/origin [get]
//	@Router			/projects/{projectId}/risks/{riskId}/origin [get]
func (s *Service) handleOrigin(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		origin, err := s.RiskDataSvc.GetRiskOrigin(r.Context(), owner, actor(r, pathName), id)
		if err != nil {
			s.failure(w, r, "get risk origin", err)
			return
		}

		web.Success(w, http.StatusOK, origin, nil)
	}
}

// handleHistory gets the ratings a risk has had
//
//	@Summary		Get Risk Rating History
//	@Description	get the likelihood and impact a risk has had, who set each and when, the latest first
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.RiskRating}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/history [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/history [get]
//	@Router			/teams/{teamId}/risks/{riskId}/history [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/history [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/history [get]
//	@Router			/projects/{projectId}/risks/{riskId}/history [get]
func (s *Service) handleHistory(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		ratings, err := s.RiskDataSvc.ListRiskRatings(r.Context(), owner, actor(r, pathName), id)
		if err != nil {
			s.failure(w, r, "list risk ratings", err)
			return
		}

		web.Success(w, http.StatusOK, ratings, nil)
	}
}

// handleRegisters lists where the caller may add risks
//
//	@Summary		List Risk Registers
//	@Description	list the organizations, departments, teams and projects the caller may add risks to
//	@Tags			risk
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.RiskSource}
//	@Failure		403	{object}	http.standardJsonResponse{}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/risk-registers [get]
func (s *Service) handleRegisters() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		places, err := s.RiskDataSvc.ListRiskRegisters(r.Context(), userID, s.projects)
		if err != nil {
			s.failure(w, r, "list risk registers", err)
			return
		}

		web.Success(w, http.StatusOK, places, nil)
	}
}

// handleLabels lists the labels a register offers
//
//	@Summary		List Risk Labels
//	@Description	list the labels of a register and those it has from the department, organization or team above
//	@Tags			risk
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=thunderdome.RiskLabelList}
//	@Failure		403	{object}	http.standardJsonResponse{}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risk-labels [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risk-labels [get]
//	@Router			/teams/{teamId}/risk-labels [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risk-labels [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risk-labels [get]
//	@Router			/projects/{projectId}/risk-labels [get]
func (s *Service) handleLabels(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		labels, err := s.RiskDataSvc.ListRiskLabels(r.Context(), owner, actor(r, pathName))
		if err != nil {
			s.failure(w, r, "list risk labels", err)
			return
		}

		web.Success(w, http.StatusOK, labels, nil)
	}
}

// labelInput reads the label of the request body
func (s *Service) labelInput(w http.ResponseWriter, r *http.Request) (thunderdome.RiskLabelInput, bool) {
	var input thunderdome.RiskLabelInput
	if !web.DecodeBody(w, r, &input) {
		return input, false
	}
	if err := input.Normalize(); err != nil {
		s.failure(w, r, "read risk label", err)
		return input, false
	}

	return input, true
}

// handleLabelCreate defines a label
//
//	@Summary		Create Risk Label
//	@Description	define a label of risks, which the register and those below it offer. Only admins may.
//	@Tags			risk
//	@Accept			json
//	@Produce		json
//	@Param			label	body		thunderdome.RiskLabelInput	true	"the label"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.RiskLabel}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risk-labels [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risk-labels [post]
//	@Router			/teams/{teamId}/risk-labels [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risk-labels [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risk-labels [post]
//	@Router			/projects/{projectId}/risk-labels [post]
func (s *Service) handleLabelCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		input, ok := s.labelInput(w, r)
		if !ok {
			return
		}
		label, err := s.RiskDataSvc.CreateRiskLabel(r.Context(), owner, actor(r, pathName), input)
		if err != nil {
			s.failure(w, r, "create risk label", err)
			return
		}

		web.Success(w, http.StatusOK, label, nil)
	}
}

// labelPath reads the register and which of its labels from the route
func labelPath(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.RiskScope, string, bool) {
	owner, ok := scope(w, r, pathName)
	if !ok {
		return owner, "", false
	}
	ids, ok := web.PathIDs(w, r, "labelId")
	if !ok {
		return owner, "", false
	}

	return owner, ids[0], true
}

// handleLabelUpdate renames or recolors a label
//
//	@Summary		Update Risk Label
//	@Description	rename or recolor one of the register's own labels. Only admins may.
//	@Tags			risk
//	@Accept			json
//	@Produce		json
//	@Param			labelId	path		string						true	"the label ID"
//	@Param			label	body		thunderdome.RiskLabelInput	true	"the label"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.RiskLabel}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risk-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risk-labels/{labelId} [put]
//	@Router			/teams/{teamId}/risk-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/risk-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risk-labels/{labelId} [put]
//	@Router			/projects/{projectId}/risk-labels/{labelId} [put]
func (s *Service) handleLabelUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := labelPath(w, r, pathName)
		if !ok {
			return
		}
		input, ok := s.labelInput(w, r)
		if !ok {
			return
		}
		label, err := s.RiskDataSvc.UpdateRiskLabel(r.Context(), owner, actor(r, pathName), id, input)
		if err != nil {
			s.failure(w, r, "update risk label", err)
			return
		}

		web.Success(w, http.StatusOK, label, nil)
	}
}

// handleLabelDelete deletes a label
//
//	@Summary		Delete Risk Label
//	@Description	delete one of the register's own labels, taking it off every risk. Only admins may.
//	@Tags			risk
//	@Produce		json
//	@Param			labelId	path		string	true	"the label ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risk-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risk-labels/{labelId} [delete]
//	@Router			/teams/{teamId}/risk-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/risk-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risk-labels/{labelId} [delete]
//	@Router			/projects/{projectId}/risk-labels/{labelId} [delete]
func (s *Service) handleLabelDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := labelPath(w, r, pathName)
		if !ok {
			return
		}
		if err := s.RiskDataSvc.DeleteRiskLabel(r.Context(), owner, actor(r, pathName), id); err != nil {
			s.failure(w, r, "delete risk label", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleExport writes a register as CSV
//
//	@Summary		Export Risks
//	@Description	the risks a register lists, closed ones among them, as CSV
//	@Tags			risk
//	@Produce		text/csv
//	@Success		200	{string}	string	"the CSV file"
//	@Failure		403	{object}	http.standardJsonResponse{}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/export [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/export [get]
//	@Router			/teams/{teamId}/risks/export [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/export [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/export [get]
//	@Router			/projects/{projectId}/risks/export [get]
func (s *Service) handleExport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		list, err := s.RiskDataSvc.ListRisks(r.Context(), owner, actor(r, pathName),
			thunderdome.RiskFilter{State: thunderdome.RiskStateAll, Projects: s.projects})
		if err != nil {
			s.failure(w, r, "export risks", err)
			return
		}
		var file bytes.Buffer
		if err := orgcsv.WriteRisks(&file, list.Risks); err != nil {
			s.failure(w, r, "export risks", err)
			return
		}

		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="risks.csv"`)
		if _, err := w.Write(file.Bytes()); err != nil {
			s.Logger.Ctx(r.Context()).Warn("risk export write error", zap.Error(err))
		}
	}
}

// handleImport adds the risks of a CSV file to a register
//
//	@Summary		Import Risks
//	@Description	Registers the risks of a CSV file with the columns Title, Likelihood and Impact, and optionally
//	@Description	Description, Response, Mitigation Plan, Owner, Review Date, Labels and Status, for those who may add
//	@Description	risks there. Rows that can't be added are reported and the rest saved. The body is the file.
//	@Tags			risk
//	@Accept			text/csv
//	@Produce		json
//	@Param			file	body		string	true	"the CSV file"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.RiskImportResult}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		413		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/import [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/import [post]
//	@Router			/teams/{teamId}/risks/import [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/import [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/import [post]
//	@Router			/projects/{projectId}/risks/import [post]
func (s *Service) handleImport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, importMaxBytes))
		if err != nil {
			if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
				web.Failure(w, http.StatusRequestEntityTooLarge,
					web.Errorf(web.EINVALID, thunderdome.ErrRiskImportTooMany.Error()))
				return
			}
			s.failure(w, r, "import risks", thunderdome.ErrRiskImportInvalid)
			return
		}
		rows, err := orgcsv.ParseRisks(data)
		if err != nil {
			s.failure(w, r, "import risks", err)
			return
		}
		result, err := s.RiskDataSvc.ImportRisks(r.Context(), owner, actor(r, pathName), rows)
		if err != nil {
			s.failure(w, r, "import risks", err)
			return
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}
