package thunderdome

import (
	"context"
	"errors"
	"slices"
)

// WikiRestrictionMaxPeople is how many people one page can be restricted to
const WikiRestrictionMaxPeople = 100

// ErrWikiRestrictionInvalid is returned for a restriction naming too many people, one twice, or none to be let in
// that aren't of the wiki
var ErrWikiRestrictionInvalid = errors.New("WIKI_RESTRICTION_INVALID")

// WikiRestrictionPerson is someone a restricted page lets in
type WikiRestrictionPerson struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	// CanEdit lets them change the page, not only read it
	CanEdit bool `json:"canEdit"`
}

// WikiRestriction is who can read and change a page, of those the wiki's owner has. The pages under it are held to
// it too, and can narrow it further. Its owner and the admins of the wiki's owner can always do both.
type WikiRestriction struct {
	// ReadRestricted is whether only the people listed, the page's owner and admins can read the page
	ReadRestricted bool `json:"readRestricted"`
	// EditRestricted is whether only the people listed who can edit, the page's owner and admins can change it
	EditRestricted bool                     `json:"editRestricted"`
	People         []*WikiRestrictionPerson `json:"people"`
	// Inherited is the page above this one that restricts it, which this one can only narrow, empty when none does
	Inherited *WikiPageLink `json:"inherited"`
}

// WikiRestrictionInput is a restriction as it is set
type WikiRestrictionInput struct {
	ReadRestricted bool `json:"readRestricted"`
	EditRestricted bool `json:"editRestricted"`
	// People are those let in, and who can change the page
	People []WikiRestrictionPersonInput `json:"people" validate:"max=100,dive"`
}

// WikiRestrictionPersonInput is someone a restriction lets in
type WikiRestrictionPersonInput struct {
	UserID  string `json:"userId" validate:"required,uuid"`
	CanEdit bool   `json:"canEdit"`
}

// Validate says whether the restriction names no one twice, and no more people than can be
func (r WikiRestrictionInput) Validate() error {
	if len(r.People) > WikiRestrictionMaxPeople {
		return ErrWikiRestrictionInvalid
	}
	seen := make([]string, 0, len(r.People))
	for _, person := range r.People {
		if slices.Contains(seen, person.UserID) {
			return ErrWikiRestrictionInvalid
		}
		seen = append(seen, person.UserID)
	}

	return nil
}

// Restricted is whether the restriction holds anyone back
func (r WikiRestrictionInput) Restricted() bool {
	return r.ReadRestricted || r.EditRestricted
}

// WikiViewer is who a wiki is read as: the filter on the pages that person may open and change
type WikiViewer struct {
	// UserID is empty for a global admin, who can open everything
	UserID string
	// Admin is whether they administer the wiki's owner, which lets them into every page of it
	Admin bool
}

type wikiViewerKey struct{}

// WithWikiViewer is the context that has the wiki's data service show only what the viewer may open. Without it
// nothing is held back, which is for the system's own work, such as sending a notice.
func WithWikiViewer(ctx context.Context, viewer WikiViewer) context.Context {
	return context.WithValue(ctx, wikiViewerKey{}, viewer)
}

// WikiViewerFrom is who the context's wiki is read as, false when it is not read as anyone
func WikiViewerFrom(ctx context.Context) (WikiViewer, bool) {
	viewer, ok := ctx.Value(wikiViewerKey{}).(WikiViewer)

	return viewer, ok
}

// ErrWikiPageRestricted is returned for a public link or a template of a page that only some can read
var ErrWikiPageRestricted = errors.New("WIKI_PAGE_RESTRICTED")
