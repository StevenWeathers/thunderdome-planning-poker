package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInviteKinds(t *testing.T) {
	assert.Equal(t, []string{"TEAM"}, InviteKinds(false, false))
	assert.Equal(t, []string{"TEAM", "ORGANIZATION", "DEPARTMENT", "PROJECT"}, InviteKinds(true, true))
}
