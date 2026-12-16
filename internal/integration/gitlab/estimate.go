package gitlab

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// weightField is the one place an estimate goes in GitLab, which is the weight of an issue. It is a Premium and Ultimate
// feature, so a Free plan leaves it out of its issues.
const weightField = "weight"

// maxWeight is the most GitLab keeps as a weight, which is a 32 bit integer
const maxWeight = math.MaxInt32

// issueOf is the project and the number within it of the issue a story came from, from its key
func issueOf(ref thunderdome.ExternalRef) (project string, iid string, err error) {
	found := issueKey.FindStringSubmatch(ref.ExternalKey)
	if found == nil || !isProject(found[1]) {
		return "", "", &thunderdome.WriteRefusedError{}
	}

	return found[1], found[2], nil
}

func issueAddress(project string, iid string) string {
	return "/projects/" + url.PathEscape(project) + "/issues/" + iid
}

// EstimateFields lists where an estimate could be written, which is the weight of the issue. An issue without a weight
// is refused with the reason, as the field would only be turned down when written to.
func (c *client) EstimateFields(ctx context.Context, ref thunderdome.ExternalRef) ([]thunderdome.EstimateField, error) {
	project, iid, err := issueOf(ref)
	if err != nil {
		return nil, err
	}
	var found map[string]json.RawMessage
	if _, err := c.get(ctx, issueAddress(project, iid), nil, &found); err != nil {
		return nil, writeError(err)
	}
	if _, ok := found[weightField]; !ok {
		return nil, noWeightError()
	}

	return []thunderdome.EstimateField{{ID: weightField, Name: "Weight", Recommended: true}}, nil
}

// SetEstimate writes a whole number of points as the weight of an issue. GitLab ignores a weight it doesn't keep
// without saying so, so what it answers with is checked.
func (c *client) SetEstimate(ctx context.Context, ref thunderdome.ExternalRef, fieldID string, value string) error {
	project, iid, err := issueOf(ref)
	if err != nil {
		return err
	}
	if fieldID != weightField {
		return &thunderdome.WriteRefusedError{}
	}
	points, err := number(value)
	if err != nil {
		return err
	}

	var updated map[string]json.RawMessage
	_, err = c.do(ctx, http.MethodPut, issueAddress(project, iid), nil, map[string]any{weightField: points}, &updated)
	if err != nil {
		return writeError(err)
	}
	var kept int
	if raw, ok := updated[weightField]; !ok || json.Unmarshal(raw, &kept) != nil || kept != points {
		return noWeightError()
	}

	return nil
}

// number reads an estimate GitLab can hold, which is a whole number of points. Weights are whole numbers, so halves and
// sizes such as XL are not sent, and nothing is rounded.
func number(value string) (int, error) {
	points, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(points) || math.IsInf(points, 0) || points < 0 || points != math.Trunc(points) ||
		points > maxWeight {
		return 0, thunderdome.ErrEstimateValueUnsupported
	}

	return int(points), nil
}

// writeError turns what GitLab says to a failed change into what the sending of estimates understands: a change it
// turns down is shown with its reason, and what is rate limited or rejected is as it is for any call
func writeError(err error) error {
	var refused *apiError
	if !errors.As(err, &refused) {
		return err
	}
	switch refused.status {
	case http.StatusForbidden:
		return &thunderdome.WriteRefusedError{
			Message: "the token can't edit the issue. It needs the api scope, and its user the Developer role or higher in the project",
		}
	case http.StatusNotFound, http.StatusGone:
		return &thunderdome.WriteRefusedError{Message: "the issue wasn't found, or the token can't see it"}
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return &thunderdome.WriteRefusedError{}
	}

	return err
}

func noWeightError() error {
	return &thunderdome.WriteRefusedError{Message: "GitLab doesn't give this issue a weight. Weights need a GitLab Premium or Ultimate plan, and some types of issue have none"}
}
