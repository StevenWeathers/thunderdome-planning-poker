package jiradatacenter

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// Myself returns who the access token belongs to
func (c *Client) Myself(ctx context.Context) (id string, name string, err error) {
	user, res, err := c.instance.User.GetSelf(ctx)
	if err != nil {
		if res != nil && res.Response != nil && res.StatusCode == http.StatusUnauthorized {
			return "", "", fmt.Errorf("%w: %w", ErrUnauthorized, err)
		}
		return "", "", err
	}
	// anything can answer 200 at a typed address, only a user means it is Jira
	if user == nil || (user.Key == "" && user.Name == "") {
		return "", "", errors.New("no account in response")
	}

	id = user.Key
	if id == "" {
		id = user.Name
	}

	return id, user.DisplayName, nil
}
