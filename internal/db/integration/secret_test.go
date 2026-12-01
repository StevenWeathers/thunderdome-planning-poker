package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSecrets(t *testing.T) {
	stored, err := SealSecret(thunderdome.ConnectionSecret{Token: "the-token"}, "key")
	require.NoError(t, err)
	assert.NotContains(t, stored, "the-token")

	secret, err := OpenSecret(stored, SecretVersion, "key")
	require.NoError(t, err)
	assert.Equal(t, "the-token", secret.Token)

	_, err = OpenSecret(stored, SecretVersion, "another key")
	assert.Error(t, err)
	_, err = OpenSecret(stored, 3, "key")
	assert.Error(t, err)
	_, err = OpenSecret("c2hvcnQ=", SecretVersion, "key")
	assert.Error(t, err)

	// tokens moved from jira_instance
	old, err := db.Encrypt("old-token", "key")
	require.NoError(t, err)
	secret, err = OpenSecret(old, 1, "key")
	require.NoError(t, err)
	assert.Equal(t, "old-token", secret.Token)
}
