package poker

import (
	"encoding/json"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"github.com/stretchr/testify/assert"
)

func TestAnonymizeVotes(t *testing.T) {
	votes := func() []*thunderdome.Vote {
		return []*thunderdome.Vote{
			{UserID: "bob", VoteValue: "13", Comment: "touches billing"},
			{UserID: "carol", VoteValue: "2"},
			{UserID: "watcher", VoteValue: "5"},
		}
	}
	spectators := map[string]bool{"watcher": true}

	t.Run("broadcast carries no voter IDs", func(t *testing.T) {
		got := anonymizeVotes(votes(), "", spectators)
		raw, _ := json.Marshal(got)

		assert.Len(t, got, 2, "spectator votes never count")
		assert.NotContains(t, string(raw), "bob")
		assert.NotContains(t, string(raw), "carol")
		assert.NotContains(t, string(raw), "watcher")
		assert.NotEqual(t, got[0].UserID, got[1].UserID)
	})

	t.Run("order says nothing about who voted first", func(t *testing.T) {
		reversed := votes()
		reversed[0], reversed[1] = reversed[1], reversed[0]

		assert.Equal(t, anonymizeVotes(votes(), "", spectators), anonymizeVotes(reversed, "", spectators))
	})

	t.Run("the caller keeps their own vote", func(t *testing.T) {
		got := anonymizeVotes(votes(), "bob", spectators)

		var ids []string
		for _, v := range got {
			ids = append(ids, v.UserID)
		}
		assert.Contains(t, ids, "bob")
		assert.NotContains(t, ids, "carol")
	})
}
