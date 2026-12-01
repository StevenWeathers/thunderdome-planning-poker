package integration

import (
	"context"
	"errors"
	"slices"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Search finds issues with one of the actor's connections
func (s *Service) Search(ctx context.Context, actor Actor, connectionID string, query string, cursor string,
) (thunderdome.IssuePage, error) {
	var page thunderdome.IssuePage
	_, err := s.read(ctx, actor, connectionID, UsedForSearch, func(reader Reader) error {
		var err error
		page, err = reader.Search(ctx, query, cursor)
		return err
	})
	if err != nil {
		return thunderdome.IssuePage{}, err
	}
	if page.Issues == nil {
		page.Issues = []thunderdome.ExternalIssue{}
	}

	return page, nil
}

// Projects lists the projects the actor can pick issues from with one of their connections
func (s *Service) Projects(ctx context.Context, actor Actor, connectionID string, query string,
) ([]thunderdome.Container, error) {
	projects := []thunderdome.Container{}
	_, err := s.read(ctx, actor, connectionID, UsedForSearch, func(reader Reader) error {
		found, err := reader.Projects(ctx, query)
		if found != nil {
			projects = found
		}
		return err
	})

	return projects, err
}

// ProjectIssueTypes lists the kinds of issue a project has
func (s *Service) ProjectIssueTypes(ctx context.Context, actor Actor, connectionID string, projectKey string,
) ([]thunderdome.IssueType, error) {
	types := []thunderdome.IssueType{}
	if !containerKeyPattern.MatchString(projectKey) {
		return types, thunderdome.ErrIssueInvalid
	}
	_, err := s.read(ctx, actor, connectionID, UsedForSearch, func(reader Reader) error {
		found, err := reader.ProjectIssueTypes(ctx, projectKey)
		if found != nil {
			types = found
		}
		return err
	})

	return types, err
}

// Issues fetches issues with their descriptions, returning also the connection they were fetched with
func (s *Service) Issues(ctx context.Context, actor Actor, connectionID string, keys []string,
) (thunderdome.Connection, []thunderdome.ExternalIssue, error) {
	keys = slices.Compact(slices.Clone(keys))
	if len(keys) == 0 || len(keys) > thunderdome.ImportMaxIssues {
		return thunderdome.Connection{}, nil, thunderdome.ErrIssueSelectionInvalid
	}

	var issues []thunderdome.ExternalIssue
	conn, err := s.read(ctx, actor, connectionID, UsedForPokerImport, func(reader Reader) error {
		var err error
		issues, err = reader.Get(ctx, keys)
		return err
	})
	if err != nil {
		return thunderdome.Connection{}, nil, err
	}

	return conn, issues, nil
}

// read calls the tool as the actor, returning only errors that are safe to show
func (s *Service) read(ctx context.Context, actor Actor, connectionID string, usedFor string,
	call func(Reader) error,
) (thunderdome.Connection, error) {
	return useClient(ctx, s, actor, connectionID, usedFor, call)
}

// useClient calls a tool as the actor with the ability it must have, returning only errors that are safe to show
func useClient[T any](ctx context.Context, s *Service, actor Actor, connectionID string, usedFor string,
	call func(T) error,
) (thunderdome.Connection, error) {
	conn, provider, err := s.usable(ctx, actor, connectionID)
	if err != nil {
		return conn, err
	}
	// a rejected token isn't sent again until it has been replaced or tested
	if conn.Status == thunderdome.ConnectionStatusReconnect {
		return conn, thunderdome.ErrConnectionReconnectRequired
	}
	secret, err := s.Store.GetSecret(ctx, conn.ID)
	if errors.Is(err, thunderdome.ErrConnectionReconnectRequired) {
		s.record(ctx, conn.ID, s.Store.RecordFailure(ctx, conn.ID, err.Error(), true))
		return conn, err
	} else if err != nil {
		return conn, err
	}

	client, err := provider.Open(conn, StaticToken(secret.Token), s.HTTPClient)
	if err == nil {
		able, ok := client.(T)
		if !ok {
			return conn, thunderdome.ErrConnectionUnsupported
		}
		err = call(able)
	}

	var queryErr *thunderdome.IssueQueryError
	switch {
	case err == nil:
		s.Used(ctx, conn.ID, usedFor)
		return conn, nil
	case errors.As(err, &queryErr):
		return conn, queryErr
	case errors.Is(err, thunderdome.ErrIssueSelectionInvalid):
		return conn, thunderdome.ErrIssueSelectionInvalid
	case errors.Is(err, thunderdome.ErrConnectionUnauthorized):
		s.Rejected(ctx, conn.ID)
		return conn, thunderdome.ErrConnectionUnauthorized
	case errors.Is(err, httpx.ErrAddressNotAllowed):
		return conn, thunderdome.ErrConnectionAddressNotAllowed
	default:
		s.Logger.Ctx(ctx).Warn("connection read failed", zap.Error(err), zap.String("provider", conn.Provider),
			zap.String("connection_id", conn.ID))
		return conn, thunderdome.ErrConnectionFailed
	}
}
