package diagram

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetDiagramShare gets a diagram's public link, with no token when it has none
func (s *Service) GetDiagramShare(ctx context.Context, scope thunderdome.DiagramScope,
	diagramID string) (*thunderdome.DiagramShare, error) {
	var token sql.NullString
	var version sql.NullInt64
	var lockedAt sql.NullTime
	var lockReason string
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	err = s.DB.QueryRowContext(ctx,
		`SELECT share_token, share_version, share_locked_at, share_lock_reason FROM thunderdome.diagram
		WHERE `+column+` = $1 AND id = $2`, ownerID, diagramID,
	).Scan(&token, &version, &lockedAt, &lockReason)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrDiagramNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get diagram share error: %w", err)
	}

	return &thunderdome.DiagramShare{
		Token:   token.String,
		Version: int(version.Int64),
		Lock:    thunderdome.NewShareLock(lockedAt.Time, lockReason),
	}, nil
}

// CreateDiagramShare gives a diagram a new public link, which replaces any it had. It shows the given published
// version, or with 0 whichever is newest when it is read.
func (s *Service) CreateDiagramShare(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
	version int) (string, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return "", err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("create diagram share error: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.diagram d SET share_token = $3, share_version = NULLIF($4::int, 0)
		WHERE d.`+column+` = $1 AND d.id = $2 AND d.share_locked_at IS NULL
			AND EXISTS (SELECT 1 FROM thunderdome.diagram_version v
				WHERE v.diagram_id = d.id AND ($4::int = 0 OR v.version = $4::int))`,
		ownerID, diagramID, token, version)
	if err != nil {
		return "", fmt.Errorf("create diagram share error: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("create diagram share error: %w", err)
	}
	if changed > 0 {
		return token, nil
	}

	share, err := s.GetDiagramShare(ctx, scope, diagramID)
	switch {
	case err != nil:
		return "", err
	case share.Lock != nil:
		return "", thunderdome.ErrPublicLinkLocked
	case version != 0:
		return "", thunderdome.ErrDiagramVersionNotFound
	}

	return "", thunderdome.ErrDiagramUnpublished
}

// DeleteDiagramShare takes a diagram's public link away, so that it no longer works
func (s *Service) DeleteDiagramShare(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) error {
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.diagram SET share_token = NULL, share_version = NULL WHERE `+column+` = $1 AND id = $2`,
		ownerID, diagramID)
	if err != nil {
		return fmt.Errorf("delete diagram share error: %w", err)
	}
	if changed, err := result.RowsAffected(); err != nil || changed == 0 {
		return errors.Join(thunderdome.ErrDiagramNotFound, err)
	}

	return nil
}

// GetSharedDiagram gets the version of a diagram that its public link shows, without the shapes' links. Those of
// archived projects, and of projects with diagrams turned off, aren't given, nor a locked one.
func (s *Service) GetSharedDiagram(ctx context.Context, token string) (*thunderdome.SharedDiagram, error) {
	if len(token) != thunderdome.DiagramShareTokenLength {
		return nil, thunderdome.ErrDiagramNotFound
	}

	shared := &thunderdome.SharedDiagram{}
	var data []byte
	err := s.DB.QueryRowContext(ctx,
		`SELECT v.name, v.version, v.created_at, v.data, COALESCE(d.project_id::text, ''),
			COALESCE(d.team_id::text, ''), COALESCE(d.department_id::text, ''), COALESCE(d.organization_id::text, '')
		FROM thunderdome.diagram d
		LEFT JOIN thunderdome.project ON project.id = d.project_id
		JOIN LATERAL (SELECT v.name, v.version, v.created_at, v.data FROM thunderdome.diagram_version v
			WHERE v.diagram_id = d.id AND (d.share_version IS NULL OR v.version = d.share_version)
			ORDER BY v.version DESC LIMIT 1) v ON TRUE
		WHERE d.share_token = $1 AND d.share_locked_at IS NULL AND `+project.Active+` AND NOT EXISTS (
			SELECT 1 FROM thunderdome.project_disabled_feature f
			WHERE f.project_id = d.project_id AND f.feature = $2)`,
		token, thunderdome.ProjectFeatureDiagrams,
	).Scan(&shared.Name, &shared.Version, &shared.PublishedAt, &data, &shared.Scope.ProjectID, &shared.Scope.TeamID,
		&shared.Scope.DepartmentID, &shared.Scope.OrganizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrDiagramNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get shared diagram error: %w", err)
	}
	if err := json.Unmarshal(data, &shared.Data); err != nil {
		return nil, fmt.Errorf("decode diagram data error: %w", err)
	}
	// they name things of the app, which the reader can't see
	shared.Data.Unlink()

	return shared, nil
}
