package gitlab

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the places an estimate goes in GitLab
const (
	// weightField is the weight of an issue, a Premium and Ultimate feature that a Free plan leaves out of its issues
	weightField = "weight"
	// labelField is a label of the issue, which every plan has and which holds what a weight can't, such as halves
	labelField = "label"
)

// labelPrefix names the labels estimates are kept in, such as points:5. A scoped label (points::5) would be replaced by
// GitLab on its own, but those are a Premium feature too, so the old label is taken off instead.
const labelPrefix = "points:"

// maxWeight is the most GitLab keeps as a weight, which is a 32 bit integer
const maxWeight = math.MaxInt32

// sizes are the t-shirt sizes a label may hold
var sizes = []string{"XXS", "XS", "S", "M", "L", "XL", "XXL", "XXXL"}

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

// EstimateFields lists where an estimate could be written: the weight of the issue, which is the field GitLab means
// for estimates, where it has one, and a label. The label is only written where it is chosen, as it makes labels in the
// project.
func (c *client) EstimateFields(ctx context.Context, ref thunderdome.ExternalRef) ([]thunderdome.EstimateField, error) {
	project, iid, err := issueOf(ref)
	if err != nil {
		return nil, err
	}
	var found map[string]json.RawMessage
	if _, err := c.get(ctx, issueAddress(project, iid), nil, &found); err != nil {
		return nil, writeError(err)
	}

	fields := make([]thunderdome.EstimateField, 0, 2)
	if _, ok := found[weightField]; ok {
		fields = append(fields, thunderdome.EstimateField{ID: weightField, Name: "Weight", Recommended: true})
	}

	return append(fields, thunderdome.EstimateField{ID: labelField, Name: "Label (" + labelPrefix + "5)"}), nil
}

// SetEstimate writes points to the weight of an issue, or to a label of it
func (c *client) SetEstimate(ctx context.Context, ref thunderdome.ExternalRef, fieldID string, value string) error {
	project, iid, err := issueOf(ref)
	if err != nil {
		return err
	}
	switch fieldID {
	case weightField:
		return c.setWeight(ctx, project, iid, value)
	case labelField:
		return c.setLabel(ctx, project, iid, value)
	}

	return &thunderdome.WriteRefusedError{}
}

// setWeight writes a whole number of points. GitLab ignores a weight it doesn't keep without saying so, so what it
// answers with is checked.
func (c *client) setWeight(ctx context.Context, project string, iid string, value string) error {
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

// setLabel gives the issue the label of the points, and takes off the label of any other it had before
func (c *client) setLabel(ctx context.Context, project string, iid string, value string) error {
	text, err := labelValue(value)
	if err != nil {
		return err
	}
	label := labelPrefix + text

	var current struct {
		Labels []string `json:"labels"`
	}
	if _, err := c.get(ctx, issueAddress(project, iid), nil, &current); err != nil {
		return writeError(err)
	}
	stale := make([]string, 0)
	for _, name := range current.Labels {
		if strings.HasPrefix(strings.ToLower(name), labelPrefix) && name != label {
			stale = append(stale, name)
		}
	}

	body := map[string]any{"add_labels": label}
	if len(stale) > 0 {
		body["remove_labels"] = strings.Join(stale, ",")
	}
	var updated struct {
		Labels []string `json:"labels"`
	}
	if _, err := c.do(ctx, http.MethodPut, issueAddress(project, iid), nil, body, &updated); err != nil {
		return writeError(err)
	}
	if !slices.Contains(updated.Labels, label) {
		return &thunderdome.WriteRefusedError{Message: "GitLab didn't add the label to the issue"}
	}

	return nil
}

// number reads an estimate a weight can hold, which is a whole number of points. Halves and sizes such as XL are not
// sent, and nothing is rounded.
func number(value string) (int, error) {
	points, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(points) || math.IsInf(points, 0) || points < 0 || points != math.Trunc(points) ||
		points > maxWeight {
		return 0, thunderdome.ErrEstimateValueUnsupported
	}

	return int(points), nil
}

// labelValue reads an estimate a label can hold, which is a number or a size. A half is kept as 0.5, as a label can't
// be trusted with a slash.
func labelValue(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "1/2" {
		return "0.5", nil
	}
	if size := strings.ToUpper(value); slices.Contains(sizes, size) {
		return size, nil
	}
	points, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(points) || math.IsInf(points, 0) || points < 0 || points > 1_000_000 {
		return "", thunderdome.ErrEstimateValueUnsupported
	}

	return strconv.FormatFloat(points, 'f', -1, 64), nil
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
	return &thunderdome.WriteRefusedError{Message: "GitLab doesn't give this issue a weight. Weights need a GitLab Premium or Ultimate plan, and some types of issue have none. Choose the label instead"}
}
