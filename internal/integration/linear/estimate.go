package linear

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// estimateField is the one place an estimate goes in Linear, which has a field for it of its own
const estimateField = "estimate"

// sizes are what Linear's t-shirt scale is in numbers, which is how it keeps them
var sizes = map[string]float64{"xs": 1, "s": 2, "m": 3, "l": 5, "xl": 8, "xxl": 13, "xxxl": 21}

const teamEstimationQuery = `query($id: String!) {
	issue(id: $id) { team { issueEstimationType } }
}`

// estimationType is how the team of an issue estimates, "notUsed" when it doesn't
func (c *client) estimationType(ctx context.Context, id string) (string, error) {
	var data struct {
		Issue *struct {
			Team struct {
				IssueEstimationType string `json:"issueEstimationType"`
			} `json:"team"`
		} `json:"issue"`
	}
	err := c.query(ctx, teamEstimationQuery, map[string]any{"id": id}, &data)
	if notFound(err) || (err == nil && data.Issue == nil) {
		return "", &thunderdome.WriteRefusedError{Message: "the issue wasn't found, or the key can't see it"}
	} else if err != nil {
		return "", writeError(err)
	}

	return data.Issue.Team.IssueEstimationType, nil
}

// EstimateFields lists where an estimate could be written, which is the estimate of the issue. A team that doesn't use
// estimates is refused with the reason, rather than shown as having no field, as that is worded for tools that have
// fields to choose from.
func (c *client) EstimateFields(ctx context.Context, issue thunderdome.ExternalRef) ([]thunderdome.EstimateField, error) {
	if !uuid.MatchString(issue.ExternalID) {
		return nil, &thunderdome.WriteRefusedError{}
	}
	kind, err := c.estimationType(ctx, issue.ExternalID)
	if err != nil {
		return nil, err
	}
	if kind == "notUsed" {
		return nil, notUsedError()
	}

	return []thunderdome.EstimateField{{ID: estimateField, Name: "Estimate", Recommended: true}}, nil
}

// SetEstimate writes an estimate to an issue. A value is a number of points, or a size where the team estimates in
// them. Whether the team's scale takes the value is for Linear to say, which it does as a refusal.
func (c *client) SetEstimate(ctx context.Context, issue thunderdome.ExternalRef, fieldID string, value string) error {
	if !uuid.MatchString(issue.ExternalID) || fieldID != estimateField {
		return &thunderdome.WriteRefusedError{}
	}
	kind, err := c.estimationType(ctx, issue.ExternalID)
	if err != nil {
		return err
	}
	if kind == "notUsed" {
		return notUsedError()
	}
	points, err := number(value, kind)
	if err != nil {
		return err
	}

	var data struct {
		IssueUpdate struct {
			Success bool `json:"success"`
		} `json:"issueUpdate"`
	}
	err = c.query(ctx, `mutation($id: String!, $estimate: Int) {
		issueUpdate(id: $id, input: { estimate: $estimate }) { success }
	}`, map[string]any{"id": issue.ExternalID, "estimate": points}, &data)
	if err != nil {
		return writeError(err)
	}
	if !data.IssueUpdate.Success {
		return &thunderdome.WriteRefusedError{}
	}

	return nil
}

// number reads an estimate Linear can hold, which is a whole number of points, or a size on a t-shirt scale
func number(value string, scale string) (int, error) {
	value = strings.TrimSpace(value)
	if size, ok := sizes[strings.ToLower(value)]; ok {
		if scale != "tShirt" {
			return 0, thunderdome.ErrEstimateValueUnsupported
		}

		return int(size), nil
	}
	points, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(points) || math.IsInf(points, 0) || points < 0 || points != math.Trunc(points) ||
		points > 1000 {
		return 0, thunderdome.ErrEstimateValueUnsupported
	}

	return int(points), nil
}

// writeError turns what Linear says to a failed change into what the sending of estimates understands: a change it
// turns down is shown with its reason, and what is rate limited or rejected is as it is for any call
func writeError(err error) error {
	if refused, ok := err.(*apiError); ok {
		switch refused.code {
		case "FORBIDDEN", "INVALID_INPUT", "USER_ERROR", "BAD_USER_INPUT", "":
			return &thunderdome.WriteRefusedError{Message: refused.message}
		}
	}

	return err
}

func notUsedError() error {
	return &thunderdome.WriteRefusedError{Message: "the team doesn't use estimates, which are turned on in the team's settings in Linear"}
}
