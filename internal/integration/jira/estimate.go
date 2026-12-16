package jira

import (
	"context"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var (
	issueID     = regexp.MustCompile(`^[0-9]{1,18}$`)
	customField = regexp.MustCompile(`^customfield_[0-9]{1,18}$`)
)

// the field Jira's own boards estimate with in team managed projects
const storyPointsType = "com.pyxis.greenhopper.jira:jsw-story-points"

// EstimateFields lists the number fields of an issue the person may set, those Jira uses for story points first.
// Sites name and number the field differently, so it is found on the issue.
func (c *client) EstimateFields(ctx context.Context, issue thunderdome.ExternalRef) ([]thunderdome.EstimateField, error) {
	if !issueID.MatchString(issue.ExternalID) {
		return nil, &thunderdome.WriteRefusedError{}
	}
	jira, err := c.open(ctx)
	if err != nil {
		return nil, err
	}
	var meta struct {
		Fields map[string]struct {
			Name   string `json:"name"`
			Schema struct {
				Type   string `json:"type"`
				Custom string `json:"custom"`
			} `json:"schema"`
		} `json:"fields"`
	}
	if err := jira.EditMeta(ctx, issue.ExternalID, &meta); err != nil {
		return nil, translate(err)
	}

	fields := make([]thunderdome.EstimateField, 0)
	for key, field := range meta.Fields {
		if field.Schema.Type != "number" || !customField.MatchString(key) {
			continue
		}
		name := strings.ToLower(field.Name)
		fields = append(fields, thunderdome.EstimateField{
			ID: key, Name: field.Name,
			Recommended: field.Schema.Custom == storyPointsType || name == "story points" || name == "story point estimate",
		})
	}
	slices.SortFunc(fields, func(a, b thunderdome.EstimateField) int {
		if a.Recommended != b.Recommended {
			if a.Recommended {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name+a.ID, b.Name+b.ID)
	})

	return fields, nil
}

// SetEstimate writes a number of points to an issue's field
func (c *client) SetEstimate(ctx context.Context, issue thunderdome.ExternalRef, fieldID string, value string) error {
	if !issueID.MatchString(issue.ExternalID) || !customField.MatchString(fieldID) {
		return &thunderdome.WriteRefusedError{}
	}
	points, err := number(value)
	if err != nil {
		return err
	}
	jira, err := c.open(ctx)
	if err != nil {
		return err
	}

	return translate(jira.SetFields(ctx, issue.ExternalID, map[string]any{fieldID: points}))
}

// number reads an estimate Jira can hold, which excludes sizes such as XL
func number(value string) (float64, error) {
	if value == "1/2" {
		return 0.5, nil
	}
	points, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(points) || math.IsInf(points, 0) || points < 0 {
		return 0, thunderdome.ErrEstimateValueUnsupported
	}

	return points, nil
}
