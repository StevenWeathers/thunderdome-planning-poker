package thunderdome

// RetroView is what decides how much of a retro's items a person is allowed to see
type RetroView struct {
	Phase                string
	BrainstormVisibility string
	AnonymousItems       bool
}

// StrictRetroView is used when the retro's settings can't be read, it shows the least
var StrictRetroView = RetroView{Phase: "brainstorm", BrainstormVisibility: "hidden", AnonymousItems: true}

// View is the retro's phase and the visibility settings that apply to it
func (r *Retro) View() RetroView {
	return RetroView{Phase: r.Phase, BrainstormVisibility: r.BrainstormVisibility, AnonymousItems: r.AnonymousItems}
}

// concealsOthers reports whether other people's feedback is kept from the viewer right now
func (v RetroView) concealsOthers() bool {
	return v.Phase == "brainstorm" && v.BrainstormVisibility == "hidden"
}

// RedactItem returns the item as the viewer may see it. The viewer's own items are returned as they are, anyone
// else's lose their author when the retro is anonymous and their content, tags, comments and reactions while
// feedback is hidden. The item passed in is never changed.
func (v RetroView) RedactItem(item *RetroItem, viewerID string) *RetroItem {
	if item == nil || (viewerID != "" && item.UserID == viewerID) {
		return item
	}
	if !v.Redacts() {
		return item
	}

	redacted := *item
	if v.AnonymousItems {
		redacted.UserID = ""
	}
	if v.concealsOthers() {
		redacted.Content = ""
		redacted.Tags = make([]string, 0)
		// the count stays so a card with discussion doesn't look empty, what was said and by whom does not
		redacted.Comments = make([]*RetroItemComment, len(item.Comments))
		for i, c := range item.Comments {
			redacted.Comments[i] = &RetroItemComment{
				ID: c.ID, ItemID: c.ItemID, CreateDate: c.CreateDate, UpdatedDate: c.UpdatedDate,
				Reactions: make([]*RetroItemCommentReaction, 0),
			}
		}
		redacted.Reactions = make([]*RetroItemReaction, 0)
	}

	return &redacted
}

// RedactItems returns the items as the viewer may see them, see RedactItem
func (v RetroView) RedactItems(items []*RetroItem, viewerID string) []*RetroItem {
	if !v.Redacts() {
		return items
	}

	redacted := make([]*RetroItem, len(items))
	for i, item := range items {
		redacted[i] = v.RedactItem(item, viewerID)
	}

	return redacted
}

// RedactRetro returns a copy of the retro with its items as the viewer may see them
func (v RetroView) RedactRetro(retro *Retro, viewerID string) *Retro {
	if retro == nil || !v.Redacts() {
		return retro
	}

	redacted := *retro
	redacted.Items = v.RedactItems(retro.Items, viewerID)

	return &redacted
}

// Redacts reports whether anyone's items are changed before they are sent to another person
func (v RetroView) Redacts() bool {
	return v.AnonymousItems || v.concealsOthers()
}

// NormalizeBrainstormVisibility maps "concealed", the old name of a weaker form of "hidden", to "hidden" so API
// clients that still send it keep working
func NormalizeBrainstormVisibility(visibility string) string {
	if visibility == "concealed" {
		return "hidden"
	}

	return visibility
}
