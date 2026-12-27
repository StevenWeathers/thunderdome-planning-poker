package risk

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ImportRisks registers each row of a file as adding it by hand would. Rows that can't be are reported, the rest saved.
func (s *Service) ImportRisks(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	rows []thunderdome.RiskImportRow) (*thunderdome.RiskImportResult, error) {
	standing, err := s.standing(ctx, scope, actor)
	if err != nil {
		return nil, err
	}
	if !standing.MayManage(scope) {
		return nil, thunderdome.ErrRiskForbidden
	}

	owners, err := s.ListRiskOwners(ctx, scope)
	if err != nil {
		return nil, err
	}
	ownerIDs := make(map[string][]string, len(owners))
	for _, o := range owners {
		name := strings.ToLower(o.Name)
		ownerIDs[name] = append(ownerIDs[name], o.ID)
	}
	labels, err := s.ListRiskLabels(ctx, scope, actor)
	if err != nil {
		return nil, err
	}
	labelIDs := make(map[string]string, len(labels.Labels))
	// a register's own label comes before one above of the same name
	for _, own := range []bool{false, true} {
		for _, l := range labels.Labels {
			if l.Own == own {
				labelIDs[strings.ToLower(l.Name)] = l.ID
			}
		}
	}

	result := &thunderdome.RiskImportResult{Errors: make([]thunderdome.RiskImportError, 0)}
	full := false
	for _, row := range rows {
		fail := func(code string, value string) {
			result.Errors = append(result.Errors, thunderdome.RiskImportError{Row: row.Row, Code: code, Value: value})
		}
		if full {
			fail(thunderdome.RiskImportLimitReached, "")
			continue
		}
		input, code, value := importInput(row, ownerIDs, labelIDs)
		if code != "" {
			fail(code, value)
			continue
		}
		made, err := s.CreateRisk(ctx, scope, actor, input)
		if errors.Is(err, thunderdome.ErrRiskLimitReached) {
			full = true
			fail(thunderdome.RiskImportLimitReached, "")
			continue
		}
		if err != nil {
			return nil, err
		}
		if strings.EqualFold(row.Status, thunderdome.RiskStateClosed) {
			if _, err := s.SetRiskClosed(ctx, scope, actor, made.ID, true); err != nil {
				return nil, err
			}
		}
		result.Imported++
	}

	return result, nil
}

// importInput is what a row says about a risk, or the code and value of why it can't be one
func importInput(row thunderdome.RiskImportRow, ownerIDs map[string][]string, labelIDs map[string]string,
) (thunderdome.RiskInput, string, string) {
	var input thunderdome.RiskInput
	if strings.TrimSpace(row.Title) == "" {
		return input, thunderdome.RiskImportMissingTitle, ""
	}
	input = thunderdome.RiskInput{
		Title: row.Title, Description: row.Description, Response: strings.ToLower(strings.TrimSpace(row.Response)),
		MitigationPlan: row.MitigationPlan, ReviewDate: row.ReviewDate,
	}
	invalid := func(column string) (thunderdome.RiskInput, string, string) {
		return input, thunderdome.RiskImportInvalidValue, column
	}
	// a file saved in another encoding would fail to store, and end the import partway
	for _, text := range []struct{ column, value string }{
		{"Title", row.Title},
		{"Description", row.Description},
		{"Mitigation Plan", row.MitigationPlan},
		{"Owner", row.Owner},
		{"Labels", strings.Join(row.Labels, ";")},
	} {
		if !utf8.ValidString(text.value) || strings.ContainsRune(text.value, 0) {
			return invalid(text.column)
		}
	}
	var err error
	if input.Likelihood, err = strconv.Atoi(strings.TrimSpace(row.Likelihood)); err != nil {
		return invalid("Likelihood")
	}
	if input.Impact, err = strconv.Atoi(strings.TrimSpace(row.Impact)); err != nil {
		return invalid("Impact")
	}
	// each column is checked on its own, so that the one at fault is named
	for _, check := range []struct {
		column string
		wrong  bool
	}{
		{"Title", utf8.RuneCountInString(strings.TrimSpace(row.Title)) > thunderdome.RiskTitleMaxLength},
		{"Description", utf8.RuneCountInString(row.Description) > thunderdome.RiskTextMaxLength},
		{"Mitigation Plan", utf8.RuneCountInString(row.MitigationPlan) > thunderdome.RiskTextMaxLength},
		{"Likelihood", input.Likelihood < 1 || input.Likelihood > thunderdome.RiskRatingMax},
		{"Impact", input.Impact < 1 || input.Impact > thunderdome.RiskRatingMax},
	} {
		if check.wrong {
			return invalid(check.column)
		}
	}
	probe := thunderdome.RiskInput{Title: "x", Likelihood: 1, Impact: 1, Response: input.Response}
	if probe.Normalize() != nil {
		return invalid("Response")
	}
	probe = thunderdome.RiskInput{Title: "x", Likelihood: 1, Impact: 1, ReviewDate: input.ReviewDate}
	if probe.Normalize() != nil {
		return invalid("Review Date")
	}
	if name := strings.TrimSpace(row.Owner); name != "" {
		found := ownerIDs[strings.ToLower(name)]
		if len(found) == 0 {
			return input, thunderdome.RiskImportUnknownOwner, name
		}
		if len(found) > 1 {
			return input, thunderdome.RiskImportAmbiguousOwner, name
		}
		input.OwnerID = found[0]
	}
	for _, name := range row.Labels {
		id, ok := labelIDs[strings.ToLower(name)]
		if !ok {
			return input, thunderdome.RiskImportUnknownLabel, name
		}
		input.LabelIDs = append(input.LabelIDs, id)
	}
	if input.Normalize() != nil {
		return invalid("Labels")
	}

	return input, "", ""
}
