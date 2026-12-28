package risk

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const attachmentSelect = `SELECT a.id, a.risk_id, a.name, a.content_type, a.size, a.created_at, u.id, COALESCE(u.name, ''),
		COALESCE(u.email, ''), COALESCE(u.avatar, ''), COALESCE(u.picture, ''), a.storage, a.storage_key
	FROM thunderdome.risk_attachment a
	LEFT JOIN thunderdome.users u ON u.id = a.created_by `

func scanAttachment(row interface{ Scan(dest ...any) error }) (*thunderdome.ItemAttachment, string, string, error) {
	a := &thunderdome.ItemAttachment{}
	var authorID sql.NullString
	var author thunderdome.ItemAssignee
	var email, place, key string
	if err := row.Scan(&a.ID, &a.ItemID, &a.Name, &a.ContentType, &a.Size, &a.CreatedAt, &authorID, &author.Name,
		&email, &author.Avatar, &author.PictureURL, &place, &key); err != nil {
		return nil, "", "", err
	}
	if authorID.Valid {
		author.ID = authorID.String
		author.GravatarHash = db.CreateGravatarHash(email)
		a.CreatedBy = &author
	}

	return a, place, key, nil
}

// attachmentsSize is how much counts towards the limit of what a risk is registered with: for a project the files of
// its work items, wiki and risks together, for any other owner those of its risks
func attachmentsSize(ctx context.Context, q interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, source thunderdome.RiskSource) (int64, error) {
	if source.Kind == thunderdome.RiskScopeProject {
		return wiki.ProjectAttachmentsSize(ctx, q, source.ID)
	}
	column, ownerID, err := scopeColumn(scopeOf(source.Kind, source.ID))
	if err != nil {
		return 0, err
	}
	var total int64
	if err := q.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(a.size), 0) FROM thunderdome.risk_attachment a
		JOIN thunderdome.risk r ON r.id = a.risk_id WHERE r.`+column+` = $1`, ownerID,
	).Scan(&total); err != nil {
		return 0, fmt.Errorf("get risk attachments size error: %w", err)
	}

	return total, nil
}

// lockOwner keeps simultaneous uploads from passing the limit together
func lockOwner(ctx context.Context, tx *sql.Tx, source thunderdome.RiskSource) error {
	table := map[string]string{
		thunderdome.RiskScopeOrganization: "organization",
		thunderdome.RiskScopeDepartment:   "organization_department",
		thunderdome.RiskScopeTeam:         "team",
		thunderdome.RiskScopeProject:      "project",
	}[source.Kind]
	if _, err := tx.ExecContext(ctx,
		`SELECT 1 FROM thunderdome.`+table+` WHERE id = $1 FOR NO KEY UPDATE`, source.ID,
	); err != nil {
		return fmt.Errorf("lock risk owner error: %w", err)
	}

	return nil
}

// ListRiskAttachments gets a risk's files, oldest first, and how many bytes count towards the limit they share
func (s *Service) ListRiskAttachments(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string) (*thunderdome.ItemAttachmentList, error) {
	r, err := s.GetRisk(ctx, scope, actor, riskID)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx, attachmentSelect+`WHERE a.risk_id = $1 ORDER BY a.created_at, a.id`, r.ID)
	if err != nil {
		return nil, fmt.Errorf("list risk attachments error: %w", err)
	}
	defer rows.Close()

	list := &thunderdome.ItemAttachmentList{Attachments: make([]*thunderdome.ItemAttachment, 0), CanUpload: r.CanEdit}
	for rows.Next() {
		a, _, _, err := scanAttachment(rows)
		if err != nil {
			return nil, fmt.Errorf("scan risk attachment error: %w", err)
		}
		list.Attachments = append(list.Attachments, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk attachments error: %w", err)
	}
	if list.UsedBytes, err = attachmentsSize(ctx, s.DB, r.Source); err != nil {
		return nil, err
	}

	return list, nil
}

// CreateRiskAttachment attaches a file that has been checked to a risk, unless the files counting towards the same
// limit would then take up more than maxTotalBytes
func (s *Service) CreateRiskAttachment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (*thunderdome.ItemAttachment, error) {
	backend := s.Storage.ActiveBackend()
	if backend == nil {
		return nil, thunderdome.ErrAttachmentsUnavailable
	}
	// a risk that isn't there, or can't be changed, is found out before the file is kept
	r, err := s.GetRisk(ctx, scope, actor, riskID)
	if err != nil {
		return nil, err
	}
	if !r.CanEdit {
		return nil, thunderdome.ErrRiskForbidden
	}

	// the file is kept before anything is locked, and taken away again when it isn't saved
	key, err := storage.NewKey(storage.KindRiskAttachment)
	if err != nil {
		return nil, err
	}
	if err := backend.Put(ctx, key, file.ContentType, file.Data); err != nil {
		return nil, fmt.Errorf("keep risk attachment error: %w", err)
	}
	var id string
	saved := false
	defer func() {
		if !saved {
			s.forgetAttachment(ctx, backend, key)
		}
	}()

	err = s.change(ctx, scope, actor, riskID, func(tx *sql.Tx, r *thunderdome.Risk) error {
		if !r.CanEdit {
			return thunderdome.ErrRiskForbidden
		}
		if err := lockOwner(ctx, tx, r.Source); err != nil {
			return err
		}
		if r.Source.Kind == thunderdome.RiskScopeProject {
			// the files of the project's wiki count too, those nothing shows any more aside
			if err := wiki.PruneProjectFiles(ctx, tx, r.Source.ID); err != nil {
				return err
			}
		}
		total, err := attachmentsSize(ctx, tx, r.Source)
		if err != nil {
			return err
		}
		if total+int64(len(file.Data)) > maxTotalBytes {
			return thunderdome.ErrAttachmentQuotaReached
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.risk_attachment (risk_id, created_by, name, content_type, size, storage, storage_key)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			r.ID, actor.UserID, file.Name, file.ContentType, len(file.Data), backend.Name(), key,
		).Scan(&id); err != nil {
			return fmt.Errorf("create risk attachment error: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	saved = true

	a, _, _, err := scanAttachment(s.DB.QueryRowContext(ctx, attachmentSelect+`WHERE a.id = $1`, id))
	if err != nil {
		return nil, fmt.Errorf("get risk attachment error: %w", err)
	}

	return a, nil
}

// GetRiskAttachment gets one of a risk's files with its bytes, for those who can view the risk
func (s *Service) GetRiskAttachment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, attachmentID string) (*thunderdome.ItemAttachment, []byte, error) {
	r, err := s.GetRisk(ctx, scope, actor, riskID)
	if err != nil {
		return nil, nil, err
	}
	a, place, key, err := scanAttachment(s.DB.QueryRowContext(ctx,
		attachmentSelect+`WHERE a.id = $1 AND a.risk_id = $2`, attachmentID, r.ID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get risk attachment error: %w", err)
	}

	backend, err := s.Storage.Backend(place)
	if err != nil {
		return nil, nil, fmt.Errorf("get risk attachment error: %w", err)
	}
	data, err := backend.Get(ctx, key, thunderdome.ItemAttachmentCeilingBytes)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get risk attachment error: %w", err)
	}

	return a, data, nil
}

// DeleteRiskAttachment removes a file from a risk: who attached it and those who manage the register may, while they
// may change the risk
func (s *Service) DeleteRiskAttachment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, attachmentID string) error {
	var place, key string
	err := s.change(ctx, scope, actor, riskID, func(tx *sql.Tx, r *thunderdome.Risk) error {
		if !r.CanEdit {
			return thunderdome.ErrRiskForbidden
		}
		var createdBy sql.NullString
		err := tx.QueryRowContext(ctx,
			`SELECT created_by, storage, storage_key FROM thunderdome.risk_attachment
			WHERE id = $1 AND risk_id = $2 FOR UPDATE`, attachmentID, r.ID,
		).Scan(&createdBy, &place, &key)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrAttachmentNotFound
		}
		if err != nil {
			return fmt.Errorf("find risk attachment error: %w", err)
		}
		if !r.CanReopen && createdBy.String != actor.UserID {
			return thunderdome.ErrAttachmentForbidden
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.risk_attachment WHERE id = $1`, attachmentID,
		); err != nil {
			return fmt.Errorf("delete risk attachment error: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	// nothing points to the file now, if it can't be removed here the sweep removes it
	if backend, err := s.Storage.Backend(place); err == nil {
		s.forgetAttachment(ctx, backend, key)
	}

	return nil
}

// forgetAttachment removes the bytes of an attachment that is gone
func (s *Service) forgetAttachment(ctx context.Context, backend storage.Backend, key string) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := backend.Delete(cleanup, key); err != nil {
		s.Logger.Ctx(ctx).Warn("remove risk attachment error", zap.Error(err), zap.String("storage", backend.Name()))
	}
}
