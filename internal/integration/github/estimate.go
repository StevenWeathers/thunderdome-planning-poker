package github

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the places an estimate goes in GitHub, which has no field of its own for one
const (
	// labelField is a label of the issue, such as points:5
	labelField = "label"
	// commentField is a comment on the issue, which is kept up to date rather than added to
	commentField = "comment"
)

// labelPrefix names the labels estimates are kept in
const labelPrefix = "points:"

// commentMarker is hidden in the comment of an estimate so that it is found again, and changed, by the next one
const commentMarker = "<!-- thunderdome-estimate -->"

// maxCommentPages is how many pages of comments are searched for the estimate before giving up and adding a new one
const maxCommentPages = 10

// sizes are the t-shirt sizes an estimate may be
var sizes = []string{"XXS", "XS", "S", "M", "L", "XL", "XXL", "XXXL"}

// issueOf is the repository and the number within it of the issue a story came from, from its key
func issueOf(ref thunderdome.ExternalRef) (repository string, number string, err error) {
	found := issueKey.FindStringSubmatch(ref.ExternalKey)
	if found == nil {
		return "", "", &thunderdome.WriteRefusedError{}
	}

	return found[1], found[2], nil
}

func issueAddress(repository string, number string) string {
	owner, name, _ := strings.Cut(repository, "/")

	return "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "/issues/" + number
}

// EstimateFields lists where an estimate could be written, a label and a comment. GitHub has no field for estimates,
// so neither is recommended and the person chooses. The issue is looked up first so that one that can't be seen is
// refused with the reason.
func (c *client) EstimateFields(ctx context.Context, ref thunderdome.ExternalRef) ([]thunderdome.EstimateField, error) {
	repository, number, err := issueOf(ref)
	if err != nil {
		return nil, err
	}
	if _, err := c.get(ctx, issueAddress(repository, number), nil, nil); err != nil {
		return nil, writeError(err)
	}

	return []thunderdome.EstimateField{
		{ID: labelField, Name: "Label (" + labelPrefix + "5)"},
		{ID: commentField, Name: "Comment"},
	}, nil
}

// SetEstimate writes points to a label of an issue, or to a comment on it
func (c *client) SetEstimate(ctx context.Context, ref thunderdome.ExternalRef, fieldID string, value string) error {
	repository, number, err := issueOf(ref)
	if err != nil {
		return err
	}
	text, err := estimateText(value)
	if err != nil {
		return err
	}

	switch fieldID {
	case labelField:
		return c.setLabel(ctx, repository, number, text)
	case commentField:
		return c.setComment(ctx, repository, number, text)
	}

	return &thunderdome.WriteRefusedError{}
}

// setLabel gives the issue the label of the points, and takes off the label of any other it had before. GitHub makes
// the label in the repository if it isn't there.
func (c *client) setLabel(ctx context.Context, repository string, number string, text string) error {
	wanted := labelPrefix + text
	address := issueAddress(repository, number)

	var current struct {
		Labels []label `json:"labels"`
	}
	if _, err := c.get(ctx, address, nil, &current); err != nil {
		return writeError(err)
	}
	stale := make([]string, 0)
	for _, name := range (issue{Labels: current.Labels}).labelNames() {
		if strings.HasPrefix(strings.ToLower(name), labelPrefix) && name != wanted {
			stale = append(stale, name)
		}
	}

	var updated []label
	if err := c.send(ctx, http.MethodPost, address+"/labels", map[string]any{"labels": []string{wanted}}, &updated); err != nil {
		return writeError(err)
	}
	if !slices.ContainsFunc(updated, func(l label) bool { return l.Name == wanted }) {
		return &thunderdome.WriteRefusedError{Message: "GitHub didn't add the label to the issue"}
	}
	for _, name := range stale {
		err := c.send(ctx, http.MethodDelete, address+"/labels/"+url.PathEscape(name), nil, nil)
		// a label already gone is what was wanted
		if err != nil && !isStatus(err, http.StatusNotFound) {
			return writeError(err)
		}
	}

	return nil
}

// setComment writes the estimate as a comment, changing the one the last estimate made where it is still there so that
// pointing a story again doesn't fill the issue with comments
func (c *client) setComment(ctx context.Context, repository string, number string, text string) error {
	address := issueAddress(repository, number)
	body := map[string]string{"body": "Estimated at **" + text + "** story points in Thunderdome.\n\n" + commentMarker}

	var me struct {
		Login string `json:"login"`
	}
	if _, err := c.get(ctx, "/user", nil, &me); err != nil {
		return writeError(err)
	}

	for page := 1; page <= maxCommentPages; page++ {
		var comments []struct {
			ID   int64  `json:"id"`
			Body string `json:"body"`
			User *struct {
				Login string `json:"login"`
			} `json:"user"`
		}
		query := url.Values{"per_page": {strconv.Itoa(perPage)}, "page": {strconv.Itoa(page)}}
		header, err := c.get(ctx, address+"/comments", query, &comments)
		if err != nil {
			return writeError(err)
		}
		for _, found := range comments {
			// only a comment of the person's own can be changed, so another's is left alone
			if found.User != nil && strings.EqualFold(found.User.Login, me.Login) &&
				strings.Contains(found.Body, commentMarker) {
				owner, name, _ := strings.Cut(repository, "/")
				path := "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "/issues/comments/" +
					strconv.FormatInt(found.ID, 10)

				return writeError(c.send(ctx, http.MethodPatch, path, body, nil))
			}
		}
		if !hasNext(header) {
			break
		}
	}

	return writeError(c.send(ctx, http.MethodPost, address+"/comments", body, nil))
}

// estimateText reads an estimate GitHub can be sent, which is a number or a size. A half is kept as 0.5, as a label
// can't be trusted with a slash.
func estimateText(value string) (string, error) {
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

func isStatus(err error, status int) bool {
	var refused *apiError

	return errors.As(err, &refused) && refused.status == status
}

// writeError turns what GitHub says to a failed change into what the sending of estimates understands: a change it
// turns down is shown with its reason, and what is rate limited or rejected is as it is for any call
func writeError(err error) error {
	var refused *apiError
	if !errors.As(err, &refused) {
		return err
	}
	switch refused.status {
	case http.StatusForbidden:
		return &thunderdome.WriteRefusedError{
			Message: "the token can't edit the issue. It needs write access to the repository's issues, and its user triage access or higher",
		}
	case http.StatusNotFound, http.StatusGone:
		return &thunderdome.WriteRefusedError{Message: "the issue wasn't found, or the token can't see it"}
	case http.StatusUnprocessableEntity, http.StatusBadRequest:
		return &thunderdome.WriteRefusedError{Message: refused.message}
	}

	return err
}
