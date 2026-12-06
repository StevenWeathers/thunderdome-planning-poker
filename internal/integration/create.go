package integration

import (
	"context"
	"errors"
	"net"
	"regexp"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// LinkStore keeps which issues were made from what
type LinkStore interface {
	// StartLink records an issue about to be made, before the tool is called
	StartLink(ctx context.Context, target thunderdome.IssueTarget, ref thunderdome.ExternalRef, title string,
		userID string, allowAnother bool) (string, error)
	CompleteLink(ctx context.Context, linkID string, ref thunderdome.ExternalRef) error
	MarkLinkUnknown(ctx context.Context, linkID string) error
	AbandonLink(ctx context.Context, linkID string) error
	SessionLinks(ctx context.Context, kind string, sessionID string) ([]*thunderdome.IssueLink, error)
	DismissUnknownLink(ctx context.Context, kind string, sessionID string, linkID string) error
}

// CreateIssueRequest is what a person asks to have made
type CreateIssueRequest struct {
	ConnectionID string
	Issue        thunderdome.NewIssue
	// AllowAnother makes an issue although the record already has one
	AllowAnother bool
}

var (
	// a container is a Jira project key, a GitHub repository as owner/repo, or a GitLab project in nested groups. Each
	// provider checks the keys it takes more strictly before using one.
	containerKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*(/[A-Za-z0-9_.-]+)*$`)
	issueTypePattern    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

// SessionLinks returns the issues made from a session's records. The caller confirms who may see the session.
func (s *Service) SessionLinks(ctx context.Context, kind string, sessionID string) ([]*thunderdome.IssueLink, error) {
	return s.Links.SessionLinks(ctx, kind, sessionID)
}

// DismissLink removes a note of an issue that may have been made. The caller confirms who may change the session.
func (s *Service) DismissLink(ctx context.Context, kind string, sessionID string, linkID string) error {
	return s.Links.DismissUnknownLink(ctx, kind, sessionID, linkID)
}

// Containers lists where the actor could make an issue
func (s *Service) Containers(ctx context.Context, actor Actor, connectionID string, query string,
) ([]thunderdome.Container, error) {
	containers := []thunderdome.Container{}
	err := s.withCreator(ctx, actor, connectionID, func(creator IssueCreator) error {
		found, err := creator.Containers(ctx, query)
		if found != nil {
			containers = found
		}
		return err
	})

	return containers, err
}

// IssueTypes lists the kinds of issue a container takes
func (s *Service) IssueTypes(ctx context.Context, actor Actor, connectionID string, containerKey string,
) ([]thunderdome.IssueType, error) {
	types := []thunderdome.IssueType{}
	if !validContainerKey(containerKey) {
		return types, thunderdome.ErrIssueInvalid
	}
	err := s.withCreator(ctx, actor, connectionID, func(creator IssueCreator) error {
		found, err := creator.IssueTypes(ctx, containerKey)
		if found != nil {
			types = found
		}
		return err
	})

	return types, err
}

func (s *Service) withCreator(ctx context.Context, actor Actor, connectionID string, call func(IssueCreator) error) error {
	conn, creator, err := s.creator(ctx, actor, connectionID)
	if err != nil {
		return err
	}
	if err := call(creator); err != nil {
		return s.writeError(ctx, conn, err)
	}

	return nil
}

// creator opens one of the actor's own connections for making issues
func (s *Service) creator(ctx context.Context, actor Actor, connectionID string,
) (thunderdome.Connection, IssueCreator, error) {
	conn, client, err := s.openOwn(ctx, actor, connectionID)
	if err != nil {
		return conn, nil, err
	}
	creator, ok := client.(IssueCreator)
	if !ok {
		return conn, nil, thunderdome.ErrConnectionUnsupported
	}

	return conn, creator, nil
}

// openOwn opens one of the actor's own connections, which must be usable and not waiting for a new token
func (s *Service) openOwn(ctx context.Context, actor Actor, connectionID string) (thunderdome.Connection, Client, error) {
	conn, provider, err := s.usable(ctx, actor, connectionID)
	if err != nil {
		return conn, nil, err
	}
	if conn.Status == thunderdome.ConnectionStatusReconnect {
		return conn, nil, thunderdome.ErrConnectionReconnectRequired
	}
	secret, err := s.Store.GetSecret(ctx, conn.ID)
	if errors.Is(err, thunderdome.ErrConnectionReconnectRequired) {
		s.record(ctx, conn.ID, s.Store.RecordFailure(ctx, conn.ID, err.Error(), true))
		return conn, nil, err
	} else if err != nil {
		return conn, nil, err
	}
	client, err := provider.Open(conn, StaticToken(secret.Token), s.HTTPClient)
	if err != nil {
		return conn, nil, s.writeError(ctx, conn, err)
	}

	return conn, client, nil
}

// CreateIssue makes an issue from a record while the person waits. A note is kept before the tool is called, and
// nothing is tried again, so that an issue is never made twice without anyone knowing. The caller confirms who may
// change the session.
func (s *Service) CreateIssue(ctx context.Context, actor Actor, target thunderdome.IssueTarget,
	request CreateIssueRequest,
) (thunderdome.IssueLink, error) {
	var link thunderdome.IssueLink
	issue, err := checkIssue(request.Issue)
	if err != nil {
		return link, err
	}
	conn, creator, err := s.creator(ctx, actor, request.ConnectionID)
	if err != nil {
		return link, err
	}
	if conn.Access != thunderdome.ConnectionAccessWrite {
		return link, thunderdome.ErrConnectionReadOnly
	}

	// a person leaving the page mustn't stop what was made from being recorded
	ctx = context.WithoutCancel(ctx)
	ref := thunderdome.ExternalRef{Provider: conn.Provider, BaseURL: siteOf(conn.BaseURL), ContainerKey: issue.ContainerKey}
	linkID, err := s.Links.StartLink(ctx, target, ref, issue.Title, actor.UserID, request.AllowAnother)
	if err != nil {
		return link, err
	}

	created, err := creator.Create(ctx, issue)
	if err != nil {
		return link, s.notCreated(ctx, conn, linkID, err)
	}

	ref.ExternalID, ref.ExternalKey, ref.URL = created.ID, created.Key, created.URL
	if err := s.Links.CompleteLink(ctx, linkID, ref); err != nil {
		s.Logger.Ctx(ctx).Error("issue made but not recorded", zap.Error(err), zap.String("link_id", linkID),
			zap.String("external_key", created.Key))
		return link, thunderdome.ErrIssueOutcomeUnknown
	}
	s.Used(ctx, conn.ID, UsedForIssue)

	return thunderdome.IssueLink{
		ID: linkID, RecordID: target.RecordID, Provider: conn.Provider, Key: created.Key, URL: created.URL,
		Title: issue.Title, State: thunderdome.LinkStateLinked,
	}, nil
}

// notCreated keeps or drops the note of an issue after a failed call, depending on whether it can have been made
func (s *Service) notCreated(ctx context.Context, conn thunderdome.Connection, linkID string, err error) error {
	if !certainlyNotMade(err) {
		s.Logger.Ctx(ctx).Warn("issue creation outcome unknown", zap.Error(err), zap.String("link_id", linkID),
			zap.String("connection_id", conn.ID))
		if markErr := s.Links.MarkLinkUnknown(ctx, linkID); markErr != nil {
			s.Logger.Ctx(ctx).Error("mark link unknown error", zap.Error(markErr), zap.String("link_id", linkID))
		}
		return thunderdome.ErrIssueOutcomeUnknown
	}
	if abandonErr := s.Links.AbandonLink(ctx, linkID); abandonErr != nil {
		s.Logger.Ctx(ctx).Error("abandon link error", zap.Error(abandonErr), zap.String("link_id", linkID))
	}

	return s.writeError(ctx, conn, err)
}

// certainlyNotMade is true only when the tool turned the request down or never received it
func certainlyNotMade(err error) bool {
	var refused *thunderdome.WriteRefusedError
	var limited *thunderdome.RateLimitedError
	var network *net.OpError

	return errors.Is(err, thunderdome.ErrConnectionUnauthorized) ||
		errors.Is(err, httpx.ErrAddressNotAllowed) ||
		errors.Is(err, httpx.ErrRedirectNotAllowed) ||
		errors.Is(err, thunderdome.ErrPageInvalid) ||
		errors.As(err, &refused) ||
		errors.As(err, &limited) ||
		(errors.As(err, &network) && network.Op == "dial")
}

// checkIssue trims and limits what is to be sent
func checkIssue(issue thunderdome.NewIssue) (thunderdome.NewIssue, error) {
	issue.Title = strings.Join(strings.Fields(issue.Title), " ")
	issue.Description = strings.TrimSpace(strings.ReplaceAll(issue.Description, "\r\n", "\n"))
	if issue.Title == "" || len([]rune(issue.Title)) > thunderdome.IssueTitleMaxLength ||
		len([]rune(issue.Description)) > thunderdome.IssueDescriptionMaxLength ||
		!validContainerKey(issue.ContainerKey) || !issueTypePattern.MatchString(issue.TypeID) {
		return issue, thunderdome.ErrIssueInvalid
	}

	return issue, nil
}

// siteOf is a tool's address as links record it
func siteOf(address string) string {
	if normalized, err := NormalizeAddress(address, false); err == nil {
		return normalized
	}

	return strings.TrimRight(address, "/")
}

// maxContainerKeyLength is the longest path a container may have, which is GitLab's limit for a project's full path
const maxContainerKeyLength = 255

// validContainerKey reports whether a container key is one a provider may be asked about
func validContainerKey(key string) bool {
	return len(key) <= maxContainerKeyLength && containerKeyPattern.MatchString(key)
}
