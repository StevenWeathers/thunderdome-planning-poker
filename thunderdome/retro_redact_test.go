package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRetroViewRedactItem(t *testing.T) {
	own := &RetroItem{ID: "1", UserID: "me", Content: "mine", Tags: []string{"a"}}
	other := &RetroItem{
		ID: "2", UserID: "them", Content: "theirs", Tags: []string{"b"},
		Comments:  []*RetroItemComment{{ID: "c"}},
		Reactions: []*RetroItemReaction{{ID: "r"}},
	}

	tests := []struct {
		name        string
		view        RetroView
		wantAuthor  string
		wantContent string
		wantEmpty   bool
	}{
		{"visible and named is left alone", RetroView{Phase: "brainstorm", BrainstormVisibility: "visible"}, "them", "theirs", false},
		{"anonymous drops the author", RetroView{Phase: "brainstorm", BrainstormVisibility: "visible", AnonymousItems: true}, "", "theirs", false},
		{"anonymous drops the author after brainstorm", RetroView{Phase: "vote", BrainstormVisibility: "hidden", AnonymousItems: true}, "", "theirs", false},
		{"hidden keeps the content back during brainstorm", RetroView{Phase: "brainstorm", BrainstormVisibility: "hidden"}, "them", "", true},
		{"hidden shows the content once brainstorm is over", RetroView{Phase: "group", BrainstormVisibility: "hidden"}, "them", "theirs", false},
		{"hidden and anonymous does both", RetroView{Phase: "brainstorm", BrainstormVisibility: "hidden", AnonymousItems: true}, "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.view.RedactItem(other, "me")

			assert.Equal(t, tt.wantAuthor, got.UserID)
			assert.Equal(t, tt.wantContent, got.Content)
			if tt.wantEmpty {
				assert.Empty(t, got.Tags)
				// the comment count survives, what was said and by whom does not
				if assert.Len(t, got.Comments, 1) {
					assert.Equal(t, "c", got.Comments[0].ID)
					assert.Empty(t, got.Comments[0].UserID)
				}
				assert.Empty(t, got.Reactions)
			} else {
				assert.Equal(t, other.Tags, got.Tags)
			}
			assert.Equal(t, "them", other.UserID, "the item passed in is not changed")
			assert.Equal(t, "theirs", other.Content, "the item passed in is not changed")
			assert.Same(t, own, tt.view.RedactItem(own, "me"), "a person's own item is theirs to see")
		})
	}

	t.Run("an item without an owner is not taken as the viewer's", func(t *testing.T) {
		got := RetroView{AnonymousItems: true}.RedactItem(&RetroItem{UserID: ""}, "")
		assert.Empty(t, got.UserID)
	})

	t.Run("nil stays nil", func(t *testing.T) {
		assert.Nil(t, RetroView{AnonymousItems: true}.RedactItem(nil, "me"))
	})
}

func TestRetroViewRedactItemsAndRetro(t *testing.T) {
	items := []*RetroItem{{ID: "1", UserID: "me", Content: "mine"}, {ID: "2", UserID: "them", Content: "theirs"}}
	view := RetroView{Phase: "brainstorm", BrainstormVisibility: "hidden", AnonymousItems: true}

	got := view.RedactItems(items, "me")

	assert.Equal(t, "mine", got[0].Content)
	assert.Equal(t, "me", got[0].UserID)
	assert.Empty(t, got[1].Content)
	assert.Empty(t, got[1].UserID)

	retro := &Retro{Name: "r", Items: items}
	redacted := view.RedactRetro(retro, "me")
	assert.Equal(t, "r", redacted.Name)
	assert.Empty(t, redacted.Items[1].Content)
	assert.Equal(t, "theirs", retro.Items[1].Content, "the retro passed in is not changed")

	plain := RetroView{Phase: "brainstorm", BrainstormVisibility: "visible"}
	assert.Same(t, retro, plain.RedactRetro(retro, "me"))
	assert.Equal(t, items, plain.RedactItems(items, "me"))
}

func TestStrictRetroViewShowsTheLeast(t *testing.T) {
	got := StrictRetroView.RedactItem(&RetroItem{UserID: "them", Content: "theirs"}, "me")

	assert.Empty(t, got.UserID)
	assert.Empty(t, got.Content)
}

func TestRetroFlowSettingsAnonymous(t *testing.T) {
	yes, no := true, false

	assert.True(t, RetroFlowSettings{}.Anonymous(), "a retro is anonymous unless it says otherwise")
	assert.False(t, RetroFlowSettings{AnonymousItems: &no}.Anonymous())
	assert.True(t, RetroFlowSettings{AnonymousItems: &yes}.Anonymous())
}

func TestNormalizeBrainstormVisibility(t *testing.T) {
	assert.Equal(t, "hidden", NormalizeBrainstormVisibility("concealed"), "the old name of hidden")
	assert.Equal(t, "hidden", NormalizeBrainstormVisibility("hidden"))
	assert.Equal(t, "visible", NormalizeBrainstormVisibility("visible"))
}
