package cloud

import (
	"context"
	"errors"
)

// Myself returns who the credentials belong to
func (c *Client) Myself(ctx context.Context) (id string, name string, err error) {
	user, _, err := c.instance.MySelf.Details(ctx, nil)
	if err != nil {
		return "", "", err
	}
	// anything can answer 200 at a typed address, only a user means it is Jira
	if user == nil || user.AccountID == "" {
		return "", "", errors.New("no account in response")
	}

	return user.AccountID, user.DisplayName, nil
}
