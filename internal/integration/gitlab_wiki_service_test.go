package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestGitLabPublishesWikiPagesThroughTheService(t *testing.T) {
	server := gitlabServer(t)
	ctx := context.Background()
	actor := integration.Actor{UserID: owner}
	conn := thunderdome.Connection{
		ID: "c1", UserID: owner, Provider: thunderdome.ProviderGitLab, BaseURL: server.URL, APIURL: server.URL,
		Access: thunderdome.ConnectionAccessWrite,
	}
	secret := thunderdome.ConnectionSecret{Token: "glpat-token"}
	page := thunderdome.NewPage{
		SpaceKey: "acme/team/widgets", Title: "Sprint 4",
		Sections: []thunderdome.PageSection{{Heading: "Went well", Items: []thunderdome.PageItem{{Text: "CI"}}}},
	}

	t.Run("a page is published", func(t *testing.T) {
		published, err := gitlabService(&store{conn: conn, secret: secret}, true).PublishPage(ctx, actor, "c1", page)
		require.NoError(t, err)
		assert.Equal(t, server.URL+"/acme/team/widgets/-/wikis/Sprint-4", published.URL)
	})

	t.Run("a connection that can only read doesn't publish", func(t *testing.T) {
		readOnly := conn
		readOnly.Access = thunderdome.ConnectionAccessRead
		_, err := gitlabService(&store{conn: readOnly, secret: secret}, true).PublishPage(ctx, actor, "c1", page)
		assert.ErrorIs(t, err, thunderdome.ErrConnectionReadOnly)
	})

	t.Run("a path that steps out of the project is refused", func(t *testing.T) {
		bad := page
		bad.SpaceKey = "acme/../widgets"
		_, err := gitlabService(&store{conn: conn, secret: secret}, true).PublishPage(ctx, actor, "c1", bad)
		assert.ErrorIs(t, err, thunderdome.ErrPageInvalid)
	})
}
