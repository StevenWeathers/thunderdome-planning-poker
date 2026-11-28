package email

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLockoutDuration(t *testing.T) {
	for minutes, want := range map[int]string{15: "15 minutes", 60: "1 hour", 240: "4 hours", 1440: "24 hours"} {
		assert.Equal(t, want, lockoutDuration(minutes))
	}
}
