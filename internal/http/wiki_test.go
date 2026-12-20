package http

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiStub struct {
	WikiDataSvc
	wikiID   string
	err      error
	input    thunderdome.WikiPageInput
	version  int
	admin    bool
	calls    int
	limit    int
	image    thunderdome.ProjectImage
	maxTotal int64
	scope    thunderdome.WikiScope
	searched string
	look     thunderdome.WikiPageLook
}

func (s *wikiStub) WikiID(_ context.Context, scope thunderdome.WikiScope) (string, error) {
	s.scope = scope
	return s.wikiID, nil
}

func (s *wikiStub) EnsureWiki(_ context.Context, scope thunderdome.WikiScope) (string, error) {
	s.scope = scope
	return "w1", nil
}

func (s *wikiStub) GetPage(context.Context, string, string) (*thunderdome.WikiPage, error) {
	return &thunderdome.WikiPage{BodyHTML: "<p>saved</p>"}, nil
}

func (s *wikiStub) CreatePage(_ context.Context, _ string, _ string, _ *string, input thunderdome.WikiPageInput) (string, error) {
	s.calls++
	s.input = input
	return "p1", s.err
}

func (s *wikiStub) UpdatePage(_ context.Context, _ string, _ string, _ string, version int, input thunderdome.WikiPageInput) error {
	s.calls++
	s.input, s.version = input, version
	return s.err
}

func (s *wikiStub) ListVersions(_ context.Context, _ string, _ string, limit int, _ int) ([]*thunderdome.WikiPageVersionSummary, error) {
	s.limit = limit
	return []*thunderdome.WikiPageVersionSummary{}, s.err
}

func (s *wikiStub) GetVersion(_ context.Context, _ string, _ string, version int) (*thunderdome.WikiPageVersion, error) {
	s.version = version
	return &thunderdome.WikiPageVersion{BodyHTML: "<p>then</p>"}, s.err
}

func (s *wikiStub) ListTrash(context.Context, string) ([]*thunderdome.WikiTrashedPage, error) {
	s.calls++
	return []*thunderdome.WikiTrashedPage{}, s.err
}

func (s *wikiStub) RestorePage(_ context.Context, _ string, _ string, _ string, admin bool) error {
	s.admin = admin
	return s.err
}

func (s *wikiStub) DeletePage(_ context.Context, _ string, _ string, _ string, admin bool) error {
	s.admin = admin
	return s.err
}

const testPageID = "0b0a1d8e-4a57-4f4e-9f43-2d4f9b0f3a11"

func (s *wikiStub) Mentionable(context.Context, thunderdome.WikiScope) ([]*thunderdome.WikiMentionable, error) {
	s.calls++
	return []*thunderdome.WikiMentionable{{ID: testPageID, Name: "Ada"}}, s.err
}

func (s *wikiStub) LinkedItems(context.Context, string, string) ([]*thunderdome.WikiLinkedItem, error) {
	return []*thunderdome.WikiLinkedItem{}, nil
}

func (s *wikiStub) ItemPages(context.Context, string, string, string) ([]*thunderdome.WikiItemPage, error) {
	return []*thunderdome.WikiItemPage{}, s.err
}

func (s *wikiStub) PageLocation(_ context.Context, pageID string) (*thunderdome.WikiItemPage, error) {
	return &thunderdome.WikiItemPage{ID: pageID}, nil
}

func (s *wikiStub) SearchPages(_ context.Context, viewerID string, params thunderdome.WikiSearchParams) (
	[]*thunderdome.WikiSearchResult, int, error,
) {
	s.searched = fmt.Sprintf("search %q %q %d %d", viewerID, params.Search, params.Limit, params.Offset)
	if params.WikiID != "" || params.OwnerID != "" || params.ChangedFrom != "" || params.ChangedTo != "" {
		s.searched += fmt.Sprintf(" wiki=%q owner=%q from=%q to=%q", params.WikiID, params.OwnerID, params.ChangedFrom,
			params.ChangedTo)
	}
	return []*thunderdome.WikiSearchResult{}, 0, s.err
}

func (s *wikiStub) ResolveLinks(context.Context, []thunderdome.WikiLinkRef, string) ([]*thunderdome.WikiResolvedLink, error) {
	return []*thunderdome.WikiResolvedLink{}, nil
}
