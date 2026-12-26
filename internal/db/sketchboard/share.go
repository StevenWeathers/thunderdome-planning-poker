package sketchboard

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

// GetSketchboardShare gets a board's public link, with no token when it has none
func (s *Service) GetSketchboardShare(ctx context.Context, scope thunderdome.SketchboardScope, id string,
) (*thunderdome.SketchboardShare, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	var token sql.NullString
	var version sql.NullInt64
	var lockedAt sql.NullTime
	var lockReason string
	err = s.DB.QueryRowContext(ctx,
		`SELECT share_token, share_version, share_locked_at, share_lock_reason FROM thunderdome.sketchboard
		WHERE `+column+` = $1 AND id = $2`, ownerID, id,
	).Scan(&token, &version, &lockedAt, &lockReason)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSketchboardNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get sketchboard share error: %w", err)
	}

	return &thunderdome.SketchboardShare{
		Token:   token.String,
		Version: int(version.Int64),
		Lock:    thunderdome.NewShareLock(lockedAt.Time, lockReason),
	}, nil
}

// CreateSketchboardShare gives a board a new public link, which replaces any it had. It shows the given published
// version, or with 0 whichever is newest when it is read.
func (s *Service) CreateSketchboardShare(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	version int,
) (string, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return "", err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("create sketchboard share error: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.sketchboard s SET share_token = $3, share_version = NULLIF($4::int, 0)
		WHERE s.`+column+` = $1 AND s.id = $2 AND s.share_locked_at IS NULL
			AND EXISTS (SELECT 1 FROM thunderdome.sketchboard_version v
				WHERE v.sketchboard_id = s.id AND ($4::int = 0 OR v.version = $4::int))`,
		ownerID, id, token, version)
	if err != nil {
		return "", fmt.Errorf("create sketchboard share error: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("create sketchboard share error: %w", err)
	}
	if changed > 0 {
		return token, nil
	}

	share, err := s.GetSketchboardShare(ctx, scope, id)
	switch {
	case err != nil:
		return "", err
	case share.Lock != nil:
		return "", thunderdome.ErrPublicLinkLocked
	case version != 0:
		return "", thunderdome.ErrSketchboardVersionNotFound
	}

	return "", thunderdome.ErrSketchboardUnpublished
}

// DeleteSketchboardShare takes a board's public link away, so that it no longer works
func (s *Service) DeleteSketchboardShare(ctx context.Context, scope thunderdome.SketchboardScope, id string) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.sketchboard SET share_token = NULL, share_version = NULL WHERE `+column+` = $1 AND id = $2`,
		ownerID, id)

	return one(result, err, thunderdome.ErrSketchboardNotFound)
}

// GetSharedSketchboard gets the version of a board that its public link shows, without its elements' links to pages of
// the app. Those of archived projects, and of projects with sketchboards turned off, aren't given, nor a locked one.
func (s *Service) GetSharedSketchboard(ctx context.Context, token string) (*thunderdome.SharedSketchboard, error) {
	if len(token) != thunderdome.SketchboardShareTokenLength {
		return nil, thunderdome.ErrSketchboardNotFound
	}

	shared := &thunderdome.SharedSketchboard{Content: &thunderdome.SketchboardContent{}}
	var data []byte
	err := s.DB.QueryRowContext(ctx,
		`SELECT v.name, v.version, v.created_at, v.data, COALESCE(s.project_id::text, ''),
			COALESCE(s.team_id::text, ''), COALESCE(s.department_id::text, ''), COALESCE(s.organization_id::text, '')
		FROM thunderdome.sketchboard s
		LEFT JOIN thunderdome.project ON project.id = s.project_id
		JOIN LATERAL (SELECT v.name, v.version, v.created_at, v.data FROM thunderdome.sketchboard_version v
			WHERE v.sketchboard_id = s.id AND (s.share_version IS NULL OR v.version = s.share_version)
			ORDER BY v.version DESC LIMIT 1) v ON TRUE
		WHERE s.share_token = $1 AND s.share_locked_at IS NULL AND `+project.Active+` AND NOT EXISTS (
			SELECT 1 FROM thunderdome.project_disabled_feature f
			WHERE f.project_id = s.project_id AND f.feature = $2)`,
		token, thunderdome.ProjectFeatureSketchboards,
	).Scan(&shared.Name, &shared.Version, &shared.PublishedAt, &data, &shared.Scope.ProjectID, &shared.Scope.TeamID,
		&shared.Scope.DepartmentID, &shared.Scope.OrganizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSketchboardNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get shared sketchboard error: %w", err)
	}
	if err := json.Unmarshal(data, shared.Content); err != nil {
		return nil, fmt.Errorf("decode sketchboard version error: %w", err)
	}
	// they name things of the app, which the reader can't see
	shared.Content.UnlinkApp()

	return shared, nil
}
