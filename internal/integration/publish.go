package integration

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var (
	// a space key, which a personal space starts with ~ and may hold the account's ID, and a GitLab project's is its
	// path, with slashes
	spaceKeyPattern = regexp.MustCompile(`^[~A-Za-z0-9_.:/-]{1,255}$`)
	// a page's ID, a number for Confluence and a path for a GitLab wiki. Each tool checks what it is given further.
	pageIDPattern = regexp.MustCompile(`^[^\s]{1,255}$`)
)

// Spaces lists the spaces of a wiki the actor could make a page in
func (s *Service) Spaces(ctx context.Context, actor Actor, connectionID string, query string,
) ([]thunderdome.Container, error) {
	spaces := []thunderdome.Container{}
	err := s.withPublisher(ctx, actor, connectionID, func(publisher PagePublisher) error {
		found, err := publisher.Spaces(ctx, query)
		if found != nil {
			spaces = found
		}
		return err
	})

	return spaces, err
}

// Pages lists the pages of a space that a page could be made under
func (s *Service) Pages(ctx context.Context, actor Actor, connectionID string, spaceKey string, query string,
) ([]thunderdome.PageParent, error) {
	pages := []thunderdome.PageParent{}
	if !spaceKeyPattern.MatchString(spaceKey) {
		return pages, thunderdome.ErrPageInvalid
	}
	err := s.withPublisher(ctx, actor, connectionID, func(publisher PagePublisher) error {
		found, err := publisher.Pages(ctx, spaceKey, query)
		if found != nil {
			pages = found
		}
		return err
	})

	return pages, err
}

// ReadSpace reads the pages of a wiki's space with the actor's connection, to be imported
func (s *Service) ReadSpace(ctx context.Context, actor Actor, connectionID string, spaceKey string, max int,
) (wikiimport.Source, error) {
	if !spaceKeyPattern.MatchString(spaceKey) {
		return nil, thunderdome.ErrPageInvalid
	}
	conn, client, err := s.openOwn(ctx, actor, connectionID)
	if err != nil {
		return nil, err
	}
	reader, ok := client.(SpaceReader)
	if !ok {
		return nil, thunderdome.ErrConnectionUnsupported
	}
	source, err := reader.ReadSpace(ctx, spaceKey, max)
	if errors.Is(err, wikiimport.ErrTooLarge) {
		return nil, err
	}
	if err != nil {
		return nil, s.writeError(ctx, conn, err)
	}
	s.Used(ctx, conn.ID, UsedForSearch)

	return source, nil
}

// PublishPage makes a page in a wiki while the person waits. Nothing is tried again, so that a page isn't made twice. A
// wiki doesn't take a second page of the same title in a space, which also stops it. The caller confirms who may
// publish what the page holds.
func (s *Service) PublishPage(ctx context.Context, actor Actor, connectionID string, page thunderdome.NewPage,
) (thunderdome.PublishedPage, error) {
	var published thunderdome.PublishedPage
	page, err := checkPage(page)
	if err != nil {
		return published, err
	}
	conn, client, err := s.openOwn(ctx, actor, connectionID)
	if err != nil {
		return published, err
	}
	publisher, ok := client.(PagePublisher)
	if !ok {
		return published, thunderdome.ErrConnectionUnsupported
	}
	if conn.Access != thunderdome.ConnectionAccessWrite {
		return published, thunderdome.ErrConnectionReadOnly
	}

	published, err = publisher.CreatePage(ctx, page)
	if err != nil {
		if !certainlyNotMade(err) {
			s.Logger.Ctx(ctx).Warn("page publishing outcome unknown", zap.Error(err), zap.String("connection_id", conn.ID))
			return published, thunderdome.ErrPageOutcomeUnknown
		}
		return published, s.writeError(ctx, conn, err)
	}
	s.Used(ctx, conn.ID, UsedForPage)

	return published, nil
}

func (s *Service) withPublisher(ctx context.Context, actor Actor, connectionID string, call func(PagePublisher) error) error {
	conn, client, err := s.openOwn(ctx, actor, connectionID)
	if err != nil {
		return err
	}
	publisher, ok := client.(PagePublisher)
	if !ok {
		return thunderdome.ErrConnectionUnsupported
	}
	if err := call(publisher); err != nil {
		return s.writeError(ctx, conn, err)
	}
	s.Used(ctx, conn.ID, UsedForSearch)

	return nil
}

// checkPage trims and limits what is to be sent
func checkPage(page thunderdome.NewPage) (thunderdome.NewPage, error) {
	page.Title = strings.Join(strings.Fields(page.Title), " ")
	if page.Title == "" || len([]rune(page.Title)) > thunderdome.PageTitleMaxLength ||
		!spaceKeyPattern.MatchString(page.SpaceKey) || (page.ParentID != "" && !pageIDPattern.MatchString(page.ParentID)) ||
		len(page.Sections) > thunderdome.PageMaxSections {
		return page, thunderdome.ErrPageInvalid
	}
	items := 0
	for _, section := range page.Sections {
		items += len(section.Items)
		for _, item := range section.Items {
			if len([]rune(item.Text)) > thunderdome.PageTextMaxLength {
				return page, thunderdome.ErrPageInvalid
			}
		}
	}
	if items > thunderdome.PageMaxItems {
		return page, thunderdome.ErrPageInvalid
	}

	return page, nil
}

// WikiPages lists the pages that the actor's connection can read, to choose which to import into a wiki
func (s *Service) WikiPages(ctx context.Context, actor Actor, connectionID string) ([]wikiimport.NotionPage, error) {
	conn, client, err := s.openOwn(ctx, actor, connectionID)
	if err != nil {
		return nil, err
	}
	reader, ok := client.(WikiPagesReader)
	if !ok {
		return nil, thunderdome.ErrConnectionUnsupported
	}
	pages, err := reader.WikiPages(ctx)
	if err != nil {
		return nil, s.readPagesError(ctx, conn, err)
	}
	s.Used(ctx, conn.ID, UsedForSearch)

	return pages, nil
}

// ReadWikiPages reads the pages chosen with the actor's connection, and those under them, to be imported into a wiki.
// What is read is only asked of the tool as the import goes on.
func (s *Service) ReadWikiPages(ctx context.Context, actor Actor, connectionID string, pageIDs []string,
) (wikiimport.Source, error) {
	conn, client, err := s.openOwn(ctx, actor, connectionID)
	if err != nil {
		return nil, err
	}
	reader, ok := client.(WikiPagesReader)
	if !ok {
		return nil, thunderdome.ErrConnectionUnsupported
	}
	source, err := reader.ReadWikiPages(ctx, pageIDs)
	if err != nil {
		return nil, s.readPagesError(ctx, conn, err)
	}
	s.Used(ctx, conn.ID, UsedForSearch)

	return source, nil
}

// readPagesError is what a person is told of pages that couldn't be read, which keeps what the import says of the tool
func (s *Service) readPagesError(ctx context.Context, conn thunderdome.Connection, err error) error {
	if errors.Is(err, wikiimport.ErrTooLarge) || errors.Is(err, wikiimport.ErrUnavailable) ||
		errors.Is(err, wikiimport.ErrNotionPage) {
		return err
	}

	return s.writeError(ctx, conn, err)
}
