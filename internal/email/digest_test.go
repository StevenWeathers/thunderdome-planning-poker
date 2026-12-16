package email

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDigestText(t *testing.T) {
	assert.Equal(t, "a b & c", digestText("<p>a</p><p><strong>b</strong> &amp; c</p>"))
	assert.Equal(t, "-", digestText("  \n "))
	assert.Equal(t, "a b c", digestText("a\n b\t c"))
	long := digestText(strings.Repeat("x", digestTextLimit+20))
	assert.Equal(t, digestTextLimit+1, len([]rune(long)), "cut short with an ellipsis")
}

func TestDigestRows(t *testing.T) {
	d := &thunderdome.TeamDigest{
		CheckinTotal: 3,
		Checkins: []*thunderdome.DigestCheckin{
			{Name: "Ada", CheckinDate: "2027-01-04", Yesterday: "Y", Today: "T", Blockers: "<b>B</b>", GoalsMet: true},
		},
		ItemsCompleted: thunderdome.DigestItems{Total: 12, Items: []*thunderdome.DigestItem{
			{Key: "TEAM-1", Title: "Done", ProjectName: "Team", Status: "Done"},
		}},
	}

	rows, more := digestRows(d)

	assert.Len(t, rows, 2)
	assert.Equal(t, "Check-in", rows[0][0].Value)
	assert.Contains(t, rows[0][2].Value, "Goals met: yes")
	assert.Equal(t, "B", digestText(d.Checkins[0].Blockers), "tags are stripped")
	assert.Equal(t, "Completed", rows[1][0].Value)
	assert.Equal(t, []string{"Check-ins: 2 more in the app.", "Completed work items: 11 more in the app."}, more)
}
