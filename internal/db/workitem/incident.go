package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/catalog"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// An incident work item has a row of its own that is made when something needs it. Until then an incident reads as
// one of the default severity that was detected when it was made, and resolved when its status was last changed to
// one that is done.
const (
	incidentSeverity = `COALESCE(n.severity, '` + thunderdome.IncidentDefaultSeverity + `')`
	incidentStarted  = `COALESCE(n.started_at, i.created_at)`
	incidentDetected = `COALESCE(n.detected_at, i.created_at)`
	incidentResolved = `CASE WHEN n.item_id IS NULL THEN CASE WHEN s.category = 'done' THEN i.updated_at END ELSE n.resolved_at END`
	// incidentFrom is the incidents of the projects, as item i, its status s, and its row n if it has one
	incidentFrom = `FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id AND t.is_incident
		JOIN thunderdome.item_status s ON s.id = i.status_id
		LEFT JOIN thunderdome.project_item_incident n ON n.item_id = i.id`
)

// seconds is the whole seconds between two times, never less than nothing
func seconds(from time.Time, to time.Time) int64 {
	return max(int64(to.Sub(from).Seconds()), 0)
}

// syncIncidentResolution keeps when an incident was resolved up to date with its status: an incident whose status is
// done was resolved, at the moment it became so, and one that is not is open again. It does nothing for other items.
func syncIncidentResolution(ctx context.Context, tx *sql.Tx, itemID string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_incident (item_id, project_id, started_at, detected_at, resolved_at)
		SELECT i.id, i.project_id, i.created_at, i.created_at, CASE WHEN s.category = 'done' THEN NOW() END
		FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id AND t.is_incident
		JOIN thunderdome.item_status s ON s.id = i.status_id
		WHERE i.id = $1
		ON CONFLICT (item_id) DO UPDATE SET updated_at = NOW(),
			resolved_at = CASE WHEN EXCLUDED.resolved_at IS NULL THEN NULL
				ELSE COALESCE(thunderdome.project_item_incident.resolved_at,
					GREATEST(EXCLUDED.resolved_at, thunderdome.project_item_incident.detected_at)) END`, itemID,
	); err != nil {
		return fmt.Errorf("sync incident resolution error: %w", err)
	}

	return nil
}

// ensureIncident makes sure the item is an incident and has its row, which a change to it needs
func ensureIncident(ctx context.Context, tx *sql.Tx, projectID string, itemID string) error {
	var isIncident bool
	err := tx.QueryRowContext(ctx,
		`SELECT t.is_incident FROM thunderdome.project_item i JOIN thunderdome.item_type t ON t.id = i.type_id
		WHERE i.project_id = $1 AND i.id = $2`, projectID, itemID,
	).Scan(&isIncident)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemNotFound
	}
	if err != nil {
		return fmt.Errorf("find incident error: %w", err)
	}
	if !isIncident {
		return thunderdome.ErrIncidentNotFound
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_incident (item_id, project_id, started_at, detected_at, resolved_at)
		SELECT i.id, i.project_id, i.created_at, i.created_at, CASE WHEN s.category = 'done' THEN i.updated_at END
		FROM thunderdome.project_item i JOIN thunderdome.item_status s ON s.id = i.status_id WHERE i.id = $1
		ON CONFLICT DO NOTHING`, itemID,
	); err != nil {
		return fmt.Errorf("create incident error: %w", err)
	}

	return nil
}

// touchItem marks the item changed, so that those looking at it read it again
func touchItem(ctx context.Context, tx *sql.Tx, itemID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET updated_at = NOW() WHERE id = $1`, itemID,
	); err != nil {
		return fmt.Errorf("touch item error: %w", err)
	}

	return nil
}

func incidentOf(startedAt time.Time, detectedAt time.Time, resolvedAt *time.Time) (detect int64, resolve *int64) {
	detect = seconds(startedAt, detectedAt)
	if resolvedAt != nil {
		value := seconds(detectedAt, *resolvedAt)
		resolve = &value
	}

	return detect, resolve
}

// GetItemIncident gets what an incident holds, with the services and postmortem the viewer can see
func (s *Service) GetItemIncident(ctx context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer,
) (*thunderdome.Incident, error) {
	return readIncident(ctx, s.DB, projectID, itemID, viewer)
}

func readIncident(ctx context.Context, q querier, projectID string, itemID string, viewer thunderdome.ItemViewer,
) (*thunderdome.Incident, error) {
	incident := &thunderdome.Incident{ItemID: itemID, Services: make([]thunderdome.IncidentService, 0),
		Runbooks: make([]thunderdome.IncidentRunbook, 0)}
	var isIncident bool
	var leadID, pageID, pageTitle sql.NullString
	err := q.QueryRowContext(ctx,
		`SELECT t.is_incident, `+incidentSeverity+`, `+incidentStarted+`, `+incidentDetected+`, `+incidentResolved+`,
			n.lead_id, COALESCE(u.name, ''), pp.id, pp.title, `+db.DisabledInProject("i.project_id", "n.lead_id")+`
		`+incidentFromAny+`
		LEFT JOIN thunderdome.users u ON u.id = n.lead_id
		LEFT JOIN thunderdome.wiki_page pp ON pp.id = n.postmortem_page_id AND pp.deleted_at IS NULL
			AND `+access.Can("pp", false, "NULLIF($3::text, '')::uuid", "FALSE")+`
		WHERE i.project_id = $1 AND i.id = $2`, projectID, itemID, viewerParam(viewer),
	).Scan(&isIncident, &incident.Severity, &incident.StartedAt, &incident.DetectedAt, &incident.ResolvedAt,
		&leadID, &incident.LeadName, &pageID, &pageTitle, &incident.LeadDisabled)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get incident error: %w", err)
	}
	if !isIncident {
		return nil, thunderdome.ErrIncidentNotFound
	}
	if leadID.Valid {
		incident.LeadID = &leadID.String
	}
	if pageID.Valid {
		incident.Postmortem = &thunderdome.IncidentPostmortem{ID: pageID.String, Title: pageTitle.String}
	}
	incident.TimeToDetectSeconds, incident.TimeToResolveSeconds = incidentOf(incident.StartedAt, incident.DetectedAt,
		incident.ResolvedAt)

	rows, err := q.QueryContext(ctx,
		`SELECT cs.id, cs.name, cs.lifecycle FROM thunderdome.catalog_service_item l
		JOIN thunderdome.catalog_service cs ON cs.id = l.service_id
		WHERE l.item_id = $1 AND `+catalog.ServiceVisibleTo("cs", "$2")+`
		ORDER BY LOWER(cs.name), cs.id`, itemID, viewerParam(viewer))
	if err != nil {
		return nil, fmt.Errorf("list incident services error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var service thunderdome.IncidentService
		if err := rows.Scan(&service.ID, &service.Name, &service.Lifecycle); err != nil {
			return nil, fmt.Errorf("scan incident service error: %w", err)
		}
		incident.Services = append(incident.Services, service)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list incident services error: %w", err)
	}

	runbooks, err := listUsedRunbooks(ctx, q, itemID, viewer)
	if err != nil {
		return nil, err
	}
	incident.Runbooks = runbooks

	return incident, nil
}

// incidentFromAny is incidentFrom for one item, whether or not it is an incident, which the caller then tells
const incidentFromAny = `FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id
		JOIN thunderdome.item_status s ON s.id = i.status_id
		LEFT JOIN thunderdome.project_item_incident n ON n.item_id = i.id`

// UpdateItemIncident changes an incident's severity, times, lead, services or postmortem. Resolving it by hand moves
// no status, as the status is what resolves it.
func (s *Service) UpdateItemIncident(ctx context.Context, projectID string, itemID string, userID string,
	viewer thunderdome.ItemViewer, input thunderdome.IncidentInput,
) (*thunderdome.Incident, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		if err := ensureIncident(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var severity string
		var startedAt, detectedAt time.Time
		var resolvedAt *time.Time
		var leadID sql.NullString
		var pageID sql.NullString
		if err := tx.QueryRowContext(ctx,
			`SELECT severity, started_at, detected_at, resolved_at, lead_id::text, postmortem_page_id::text
			FROM thunderdome.project_item_incident WHERE item_id = $1 FOR UPDATE`, itemID,
		).Scan(&severity, &startedAt, &detectedAt, &resolvedAt, &leadID, &pageID); err != nil {
			return fmt.Errorf("lock incident error: %w", err)
		}

		if input.Severity != nil {
			severity = *input.Severity
		}
		if input.StartedAt != nil {
			startedAt = *input.StartedAt
		}
		if input.DetectedAt != nil {
			detectedAt = *input.DetectedAt
		}
		switch {
		case input.ResolvedAt != nil:
			resolvedAt = input.ResolvedAt
		case input.ClearResolvedAt:
			resolvedAt = nil
		}
		if err := thunderdome.CheckIncidentTimes(startedAt, detectedAt, resolvedAt); err != nil {
			return err
		}

		if input.LeadID != nil {
			leadID = sql.NullString{String: *input.LeadID, Valid: *input.LeadID != ""}
			if leadID.Valid {
				var found bool
				if err := tx.QueryRowContext(ctx,
					`SELECT EXISTS (SELECT 1 `+assignableFrom+` AND u.id = $2)`, projectID, leadID.String,
				).Scan(&found); err != nil {
					return fmt.Errorf("check incident lead error: %w", err)
				}
				if !found {
					return thunderdome.ErrIncidentInvalid
				}
			}
		}
		if input.PostmortemPageID != nil {
			pageID = sql.NullString{String: *input.PostmortemPageID, Valid: *input.PostmortemPageID != ""}
			if pageID.Valid {
				if err := checkPostmortemPage(ctx, tx, projectID, pageID.String, viewer); err != nil {
					return err
				}
			}
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item_incident SET severity = $2, started_at = $3, detected_at = $4,
				resolved_at = $5, lead_id = NULLIF($6, '')::uuid, postmortem_page_id = NULLIF($7, '')::uuid,
				updated_at = NOW()
			WHERE item_id = $1`,
			itemID, severity, startedAt, detectedAt, resolvedAt, leadID.String, pageID.String,
		); err != nil {
			return fmt.Errorf("update incident error: %w", err)
		}

		if input.ServiceIDs != nil {
			if err := setIncidentServices(ctx, tx, projectID, itemID, userID, viewer, *input.ServiceIDs); err != nil {
				return err
			}
		}
		if input.RunbookIDs != nil {
			if err := setIncidentRunbooks(ctx, tx, projectID, itemID, userID, viewer, *input.RunbookIDs); err != nil {
				return err
			}
		}

		return touchItem(ctx, tx, itemID)
	})
	if err != nil {
		return nil, err
	}

	return readIncident(ctx, s.DB, projectID, itemID, viewer)
}

// checkPostmortemPage makes sure the page is one of the project's wiki that the viewer can read
func checkPostmortemPage(ctx context.Context, tx *sql.Tx, projectID string, pageID string,
	viewer thunderdome.ItemViewer,
) error {
	var found bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page pp JOIN thunderdome.wiki w ON w.id = pp.wiki_id
			WHERE pp.id = $1 AND w.project_id = $2 AND pp.deleted_at IS NULL
				AND `+access.Can("pp", false, "NULLIF($3::text, '')::uuid", "FALSE")+`)`,
		pageID, projectID, viewerParam(viewer),
	).Scan(&found); err != nil {
		return fmt.Errorf("check incident postmortem error: %w", err)
	}
	if !found {
		return thunderdome.ErrIncidentPostmortemInvalid
	}

	return nil
}

// setIncidentServices makes the services the viewer can see that an incident affects those named. Those the viewer
// can't see are left as they are. The services must be ones the project is linked to, or already affected.
func setIncidentServices(ctx context.Context, tx *sql.Tx, projectID string, itemID string, userID string,
	viewer thunderdome.ItemViewer, serviceIDs []string,
) error {
	for _, id := range serviceIDs {
		var allowed bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.catalog_service cs
				WHERE cs.id::text = $1 AND `+catalog.ServiceVisibleTo("cs", "$4")+`
					AND (EXISTS (SELECT 1 FROM thunderdome.catalog_service_project sp
							WHERE sp.service_id = cs.id AND sp.project_id = $2)
						OR EXISTS (SELECT 1 FROM thunderdome.catalog_service_item l
							WHERE l.service_id = cs.id AND l.item_id = $3)))`,
			id, projectID, itemID, viewerParam(viewer),
		).Scan(&allowed); err != nil {
			return fmt.Errorf("check incident service error: %w", err)
		}
		if !allowed {
			return thunderdome.ErrIncidentInvalid
		}
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.catalog_service_item l USING thunderdome.catalog_service cs
		WHERE cs.id = l.service_id AND l.item_id = $1 AND NOT (l.service_id::text = ANY($2::text[]))
			AND `+catalog.ServiceVisibleTo("cs", "$3"), itemID, serviceIDs, viewerParam(viewer),
	); err != nil {
		return fmt.Errorf("remove incident services error: %w", err)
	}

	for _, id := range serviceIDs {
		var affecting int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.catalog_service_item WHERE service_id = $1 AND item_id <> $2`, id, itemID,
		).Scan(&affecting); err != nil {
			return fmt.Errorf("count service items error: %w", err)
		}
		if affecting >= thunderdome.CatalogServiceMaxRelated {
			return thunderdome.ErrIncidentLimitReached
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.catalog_service_item (service_id, item_id, created_by)
			VALUES ($1, $2, NULLIF($3, '')::uuid) ON CONFLICT DO NOTHING`, id, itemID, userID,
		); err != nil {
			return fmt.Errorf("add incident service error: %w", err)
		}
	}

	return nil
}

// ListIncidentServices gets the services of the catalog an incident can be said to affect: those the project is
// linked to and the viewer can see
func (s *Service) ListIncidentServices(ctx context.Context, projectID string, viewer thunderdome.ItemViewer,
) ([]thunderdome.IncidentService, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT cs.id, cs.name, cs.lifecycle FROM thunderdome.catalog_service cs
		JOIN thunderdome.catalog_service_project sp ON sp.service_id = cs.id
		WHERE sp.project_id = $1 AND `+catalog.ServiceVisibleTo("cs", "$2")+`
		ORDER BY LOWER(cs.name), cs.id`, projectID, viewerParam(viewer))
	if err != nil {
		return nil, fmt.Errorf("list incident service choices error: %w", err)
	}
	defer rows.Close()

	services := make([]thunderdome.IncidentService, 0)
	for rows.Next() {
		var service thunderdome.IncidentService
		if err := rows.Scan(&service.ID, &service.Name, &service.Lifecycle); err != nil {
			return nil, fmt.Errorf("scan incident service choice error: %w", err)
		}
		services = append(services, service)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list incident service choices error: %w", err)
	}

	return services, nil
}

const incidentEventColumns = `e.id, e.item_id, e.occurred_at, e.note, e.created_by, COALESCE(u.name, ''), e.created_at`

const incidentEventTables = `FROM thunderdome.project_item_incident_event e
	LEFT JOIN thunderdome.users u ON u.id = e.created_by`

func scanIncidentEvent(row interface{ Scan(dest ...any) error }) (*thunderdome.IncidentEvent, error) {
	e := &thunderdome.IncidentEvent{}
	var createdBy sql.NullString
	if err := row.Scan(&e.ID, &e.ItemID, &e.OccurredAt, &e.Note, &createdBy, &e.CreatedByName, &e.CreatedAt); err != nil {
		return nil, err
	}
	if createdBy.Valid {
		e.CreatedBy = &createdBy.String
	}

	return e, nil
}

// ListIncidentEvents gets the notes of an incident's timeline, the earliest first
func (s *Service) ListIncidentEvents(ctx context.Context, projectID string, itemID string,
) ([]*thunderdome.IncidentEvent, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+incidentEventColumns+` `+incidentEventTables+`
		WHERE e.item_id = $1 ORDER BY e.occurred_at, e.created_at, e.id`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list incident events error: %w", err)
	}
	defer rows.Close()

	events := make([]*thunderdome.IncidentEvent, 0)
	for rows.Next() {
		e, err := scanIncidentEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("scan incident event error: %w", err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list incident events error: %w", err)
	}

	return events, nil
}

func getIncidentEvent(ctx context.Context, q querier, eventID string) (*thunderdome.IncidentEvent, error) {
	e, err := scanIncidentEvent(q.QueryRowContext(ctx,
		`SELECT `+incidentEventColumns+` `+incidentEventTables+` WHERE e.id = $1`, eventID))
	if err != nil {
		return nil, fmt.Errorf("get incident event error: %w", err)
	}

	return e, nil
}

// AddIncidentEvent adds a note to an incident's timeline. The input must be normalized.
func (s *Service) AddIncidentEvent(ctx context.Context, projectID string, itemID string, userID string,
	input thunderdome.IncidentEventInput,
) (*thunderdome.IncidentEvent, error) {
	var added *thunderdome.IncidentEvent
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		if err := ensureIncident(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		// the project lock keeps simultaneous additions from passing the limit together
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_item_incident_event WHERE item_id = $1`, itemID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count incident events error: %w", err)
		}
		if count >= thunderdome.IncidentEventMaxPerItem {
			return thunderdome.ErrIncidentLimitReached
		}

		var id string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_item_incident_event (item_id, project_id, occurred_at, note, created_by)
			VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid) RETURNING id`,
			itemID, projectID, input.OccurredAt, input.Note, userID,
		).Scan(&id); err != nil {
			return fmt.Errorf("create incident event error: %w", err)
		}
		event, err := getIncidentEvent(ctx, tx, id)
		if err != nil {
			return err
		}
		added = event

		return touchItem(ctx, tx, itemID)
	})
	if err != nil {
		return nil, err
	}

	return added, nil
}

// UpdateIncidentEvent changes the time or the text of a note
func (s *Service) UpdateIncidentEvent(ctx context.Context, projectID string, itemID string, eventID string,
	patch thunderdome.IncidentEventPatch,
) (*thunderdome.IncidentEvent, error) {
	var updated *thunderdome.IncidentEvent
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var locked string
		err := tx.QueryRowContext(ctx,
			`SELECT id FROM thunderdome.project_item_incident_event
			WHERE id = $1 AND item_id = $2 AND project_id = $3 FOR UPDATE`, eventID, itemID, projectID,
		).Scan(&locked)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrIncidentEventNotFound
		}
		if err != nil {
			return fmt.Errorf("lock incident event error: %w", err)
		}

		event, err := getIncidentEvent(ctx, tx, eventID)
		if err != nil {
			return err
		}
		if patch.Note != nil {
			event.Note = *patch.Note
		}
		if patch.OccurredAt != nil {
			event.OccurredAt = *patch.OccurredAt
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item_incident_event SET occurred_at = $2, note = $3 WHERE id = $1`,
			eventID, event.OccurredAt, event.Note,
		); err != nil {
			return fmt.Errorf("update incident event error: %w", err)
		}
		if updated, err = getIncidentEvent(ctx, tx, eventID); err != nil {
			return err
		}

		return touchItem(ctx, tx, itemID)
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// DeleteIncidentEvent removes a note from an incident's timeline
func (s *Service) DeleteIncidentEvent(ctx context.Context, projectID string, itemID string, eventID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		result, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_item_incident_event WHERE id = $1 AND item_id = $2 AND project_id = $3`,
			eventID, itemID, projectID)
		if err != nil {
			return fmt.Errorf("delete incident event error: %w", err)
		}
		if count, err := result.RowsAffected(); err != nil || count == 0 {
			return errors.Join(thunderdome.ErrIncidentEventNotFound, err)
		}

		return touchItem(ctx, tx, itemID)
	})
}

// ListIncidentActions gets the work items made from an incident's postmortem, as the viewer may see them
func (s *Service) ListIncidentActions(ctx context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.IncidentAction, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT item_id FROM thunderdome.project_item_incident_action WHERE incident_id = $1
		ORDER BY created_at, item_id`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list incident actions error: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan incident action error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list incident actions error: %w", err)
	}

	found, err := s.GetLinkedItems(ctx, viewer, ids)
	if err != nil {
		return nil, err
	}
	actions := make([]*thunderdome.IncidentAction, 0, len(ids))
	for _, id := range ids {
		if item := found[id]; item != nil {
			actions = append(actions, &thunderdome.IncidentAction{Item: *item})
		}
	}

	return actions, nil
}

// CreateIncidentAction makes a work item in the incident's project from its postmortem, the way a retro's action item
// makes one, and keeps it with the incident. The input must be normalized.
func (s *Service) CreateIncidentAction(ctx context.Context, projectID string, itemID string, userID string,
	viewer thunderdome.ItemViewer, input thunderdome.IncidentActionInput,
) (*thunderdome.IncidentAction, error) {
	var actionID string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		if err := ensureIncident(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var count int
		var key string
		if err := tx.QueryRowContext(ctx,
			`SELECT (SELECT COUNT(*) FROM thunderdome.project_item_incident_action WHERE incident_id = $1),
				(SELECT item_key FROM thunderdome.project_item WHERE id = $1)`, itemID,
		).Scan(&count, &key); err != nil {
			return fmt.Errorf("count incident actions error: %w", err)
		}
		if count >= thunderdome.IncidentActionMaxPerItem {
			return thunderdome.ErrIncidentLimitReached
		}

		lookups, err := s.projectLookups(ctx, tx, projectID)
		if err != nil {
			return err
		}
		typeID := ""
		for _, entry := range lookups.Types {
			if entry.Hidden || entry.IsIncident || entry.IsRequirement {
				continue
			}
			if entry.Key == "task" && entry.IsGlobal {
				typeID = entry.ID
				break
			}
			// any other standard type will do
			if typeID == "" && entry.HierarchyLevel == 1 {
				typeID = entry.ID
			}
		}

		action := thunderdome.ItemInput{
			Title: input.Title, TypeID: typeID, ActorID: userID,
			Description: plainToHTML("Action item from the postmortem of incident " + key),
		}
		if err := action.Normalize(); err != nil {
			return err
		}
		if actionID, err = s.createItem(ctx, tx, projectID, userID, action); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_incident_action (incident_id, item_id, created_by)
			VALUES ($1, $2, NULLIF($3, '')::uuid)`, itemID, actionID, userID,
		); err != nil {
			return fmt.Errorf("link incident action error: %w", err)
		}

		return touchItem(ctx, tx, itemID)
	})
	if err != nil {
		return nil, err
	}

	found, err := s.GetLinkedItems(ctx, viewer, []string{actionID})
	if err != nil {
		return nil, err
	}
	item := found[actionID]
	if item == nil {
		return nil, thunderdome.ErrItemNotFound
	}

	return &thunderdome.IncidentAction{Item: *item}, nil
}

// reportMean is a mean of seconds from their sum and count, nil with none
func reportMean(sum sql.NullFloat64, count int) *int64 {
	if count == 0 || !sum.Valid {
		return nil
	}
	value := int64(sum.Float64 / float64(count))

	return &value
}

// GetIncidentReport counts the incidents of a project detected in the last days: by severity and by month, with how
// long they took to detect and resolve, and the services that had them more than once. Archived items are left out.
func (s *Service) GetIncidentReport(ctx context.Context, projectID string, days int, viewer thunderdome.ItemViewer,
) (*thunderdome.IncidentReport, error) {
	var exists bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project WHERE id = $1)`, projectID,
	).Scan(&exists); err != nil {
		return nil, fmt.Errorf("find project error: %w", err)
	}
	if !exists {
		return nil, thunderdome.ErrProjectNotFound
	}

	days = min(max(days, 1), thunderdome.IncidentReportMaxDays)
	since := time.Now().UTC().AddDate(0, 0, -days)
	report := &thunderdome.IncidentReport{
		Days: days, BySeverity: make([]*thunderdome.IncidentReportSeverity, 0),
		ByMonth:        make([]*thunderdome.IncidentReportMonth, 0),
		RepeatServices: make([]*thunderdome.IncidentReportService, 0), Incidents: make([]*thunderdome.IncidentSummary, 0),
	}
	where := `WHERE i.project_id = $1 AND i.archived_at IS NULL AND ` + incidentDetected + ` >= $2`
	resolvedSeconds := `EXTRACT(EPOCH FROM ` + incidentResolved + ` - ` + incidentDetected + `)`
	detectSeconds := `EXTRACT(EPOCH FROM ` + incidentDetected + ` - ` + incidentStarted + `)`

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+incidentSeverity+` AS severity, COUNT(*), COUNT(`+incidentResolved+`),
			SUM(`+resolvedSeconds+`), SUM(`+detectSeconds+`) FILTER (WHERE `+incidentResolved+` IS NOT NULL)
		`+incidentFrom+` `+where+` GROUP BY 1 ORDER BY 1`, projectID, since)
	if err != nil {
		return nil, fmt.Errorf("get incident report error: %w", err)
	}
	defer rows.Close()

	var resolveSum, detectSum float64
	for rows.Next() {
		row := &thunderdome.IncidentReportSeverity{}
		var resolved int
		var resolveTotal, detectTotal sql.NullFloat64
		if err := rows.Scan(&row.Severity, &row.Count, &resolved, &resolveTotal, &detectTotal); err != nil {
			return nil, fmt.Errorf("scan incident report error: %w", err)
		}
		row.MeanTimeToResolveSeconds = reportMean(resolveTotal, resolved)
		report.BySeverity = append(report.BySeverity, row)
		report.Total += row.Count
		report.Resolved += resolved
		resolveSum += resolveTotal.Float64
		detectSum += detectTotal.Float64
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get incident report error: %w", err)
	}
	report.Open = report.Total - report.Resolved
	if report.Resolved > 0 {
		report.MeanTimeToResolveSeconds = reportMean(sql.NullFloat64{Float64: resolveSum, Valid: true}, report.Resolved)
		report.MeanTimeToDetectSeconds = reportMean(sql.NullFloat64{Float64: detectSum, Valid: true}, report.Resolved)
	}
	// every severity is shown, so that a month or a quarter without a sev1 reads as none
	for _, severity := range thunderdome.IncidentSeverities {
		if !slices.ContainsFunc(report.BySeverity, func(r *thunderdome.IncidentReportSeverity) bool {
			return r.Severity == severity
		}) {
			report.BySeverity = append(report.BySeverity, &thunderdome.IncidentReportSeverity{Severity: severity})
		}
	}
	slices.SortFunc(report.BySeverity, func(a, b *thunderdome.IncidentReportSeverity) int {
		return slices.Index(thunderdome.IncidentSeverities, a.Severity) -
			slices.Index(thunderdome.IncidentSeverities, b.Severity)
	})

	if err := s.reportMonths(ctx, report, where, resolvedSeconds, projectID, since); err != nil {
		return nil, err
	}
	if err := s.reportRepeats(ctx, report, where, projectID, since, viewer); err != nil {
		return nil, err
	}

	return report, s.reportList(ctx, report, where, resolvedSeconds, projectID, since)
}

func (s *Service) reportMonths(ctx context.Context, report *thunderdome.IncidentReport, where string,
	resolvedSeconds string, projectID string, since time.Time,
) error {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT to_char(date_trunc('month', `+incidentDetected+` AT TIME ZONE 'UTC'), 'YYYY-MM') AS month,
			COUNT(*), COUNT(`+incidentResolved+`), SUM(`+resolvedSeconds+`)
		`+incidentFrom+` `+where+` GROUP BY 1 ORDER BY 1`, projectID, since)
	if err != nil {
		return fmt.Errorf("get incident report months error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		row := &thunderdome.IncidentReportMonth{}
		var resolved int
		var total sql.NullFloat64
		if err := rows.Scan(&row.Month, &row.Count, &resolved, &total); err != nil {
			return fmt.Errorf("scan incident report month error: %w", err)
		}
		row.MeanTimeToResolveSeconds = reportMean(total, resolved)
		report.ByMonth = append(report.ByMonth, row)
	}

	return rows.Err()
}

func (s *Service) reportRepeats(ctx context.Context, report *thunderdome.IncidentReport, where string,
	projectID string, since time.Time, viewer thunderdome.ItemViewer,
) error {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT cs.id, cs.name, COUNT(*) AS incidents
		`+incidentFrom+`
		JOIN thunderdome.catalog_service_item l ON l.item_id = i.id
		JOIN thunderdome.catalog_service cs ON cs.id = l.service_id
		`+where+` AND `+catalog.ServiceVisibleTo("cs", "$3")+`
		GROUP BY cs.id, cs.name HAVING COUNT(*) >= $4
		ORDER BY incidents DESC, LOWER(cs.name), cs.id LIMIT 20`,
		projectID, since, viewerParam(viewer), thunderdome.IncidentRepeatMinimum)
	if err != nil {
		return fmt.Errorf("get incident report services error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		row := &thunderdome.IncidentReportService{}
		if err := rows.Scan(&row.ID, &row.Name, &row.Count); err != nil {
			return fmt.Errorf("scan incident report service error: %w", err)
		}
		report.RepeatServices = append(report.RepeatServices, row)
	}

	return rows.Err()
}

func (s *Service) reportList(ctx context.Context, report *thunderdome.IncidentReport, where string,
	resolvedSeconds string, projectID string, since time.Time,
) error {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+linkedColumns+`, `+incidentSeverity+`, `+incidentDetected+`, `+incidentResolved+`,
			`+resolvedSeconds+`, n.postmortem_page_id IS NOT NULL
		`+incidentFrom+`
		JOIN thunderdome.project ON project.id = i.project_id
		`+where+` ORDER BY `+incidentDetected+` DESC, i.id LIMIT $3`,
		projectID, since, thunderdome.IncidentReportListLimit+1)
	if err != nil {
		return fmt.Errorf("list incident report error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		row := &thunderdome.IncidentSummary{}
		var ttr sql.NullFloat64
		if err := scanLinked(rows, &row.LinkedItem, &row.Severity, &row.DetectedAt, &row.ResolvedAt, &ttr,
			&row.HasPostmortem); err != nil {
			return fmt.Errorf("scan incident report item error: %w", err)
		}
		if ttr.Valid {
			value := max(int64(ttr.Float64), 0)
			row.TimeToResolveSeconds = &value
		}
		report.Incidents = append(report.Incidents, row)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list incident report error: %w", err)
	}
	if len(report.Incidents) > thunderdome.IncidentReportListLimit {
		report.Incidents = report.Incidents[:thunderdome.IncidentReportListLimit]
		report.IncidentsTruncated = true
	}

	return nil
}

// incidentRunbookColumns are what an incident lists of a runbook, which is page wp of wiki w with its runbook r, and
// whether it is for a service that the incident affects, whose parameter is the second format argument
const incidentRunbookColumns = `wp.id, wp.title, r.severity, COALESCE(to_char(r.last_tested_on, 'YYYY-MM-DD'), ''),
	%[1]s, ` + catalog.WikiOwnerPath + `,
	EXISTS (SELECT 1 FROM thunderdome.catalog_service_wiki_page sl
		JOIN thunderdome.catalog_service_item si ON si.service_id = sl.service_id
		WHERE sl.page_id = wp.id AND si.item_id = %[2]s)`

const incidentRunbookTables = `FROM thunderdome.wiki_runbook r
	JOIN thunderdome.wiki_page wp ON wp.id = r.page_id AND wp.deleted_at IS NULL
	JOIN thunderdome.wiki w ON w.id = wp.wiki_id`

func scanIncidentRunbook(row interface{ Scan(dest ...any) error }) (thunderdome.IncidentRunbook, error) {
	var runbook thunderdome.IncidentRunbook
	err := row.Scan(&runbook.ID, &runbook.Title, &runbook.Severity, &runbook.LastTestedOn, &runbook.Verification,
		&runbook.WikiOwner, &runbook.ForServices)

	return runbook, err
}

func incidentRunbooks(ctx context.Context, q querier, query string, args ...any) ([]thunderdome.IncidentRunbook, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list incident runbooks error: %w", err)
	}
	defer rows.Close()

	runbooks := make([]thunderdome.IncidentRunbook, 0)
	for rows.Next() {
		runbook, err := scanIncidentRunbook(rows)
		if err != nil {
			return nil, fmt.Errorf("scan incident runbook error: %w", err)
		}
		runbooks = append(runbooks, runbook)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list incident runbooks error: %w", err)
	}

	return runbooks, nil
}

// listUsedRunbooks gets the runbooks used in an incident that the viewer can read
func listUsedRunbooks(ctx context.Context, q querier, itemID string, viewer thunderdome.ItemViewer,
) ([]thunderdome.IncidentRunbook, error) {
	return incidentRunbooks(ctx, q,
		`SELECT `+fmt.Sprintf(incidentRunbookColumns, access.VerificationStatus("wp"), "$1")+`
		`+incidentRunbookTables+`
		JOIN thunderdome.project_item_incident_runbook u ON u.page_id = wp.id
		WHERE u.incident_id = $1 AND `+access.Can("wp", false, "NULLIF($2::text, '')::uuid", "FALSE")+`
		ORDER BY LOWER(wp.title), wp.id`, itemID, viewerParam(viewer))
}

// ListIncidentRunbooks gets the runbooks an incident may be said to have used, which the viewer can read: those of the
// project's wiki and those for a service the project is linked to or the incident affects, the ones for the services
// the incident affects first
func (s *Service) ListIncidentRunbooks(ctx context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer,
) ([]thunderdome.IncidentRunbook, error) {
	var isIncident bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT t.is_incident FROM thunderdome.project_item i JOIN thunderdome.item_type t ON t.id = i.type_id
		WHERE i.project_id = $1 AND i.id = $2`, projectID, itemID,
	).Scan(&isIncident)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("check incident error: %w", err)
	}
	if !isIncident {
		return nil, thunderdome.ErrIncidentNotFound
	}

	return incidentRunbooks(ctx, s.DB,
		`SELECT `+fmt.Sprintf(incidentRunbookColumns, access.VerificationStatus("wp"), "$2")+`
		`+incidentRunbookTables+`
		WHERE `+access.Can("wp", false, "NULLIF($3::text, '')::uuid", "FALSE")+`
			AND (w.project_id = $1 OR EXISTS (SELECT 1 FROM thunderdome.catalog_service_wiki_page l
				WHERE l.page_id = wp.id AND (l.service_id IN (
						SELECT service_id FROM thunderdome.catalog_service_project WHERE project_id = $1)
					OR l.service_id IN (SELECT service_id FROM thunderdome.catalog_service_item WHERE item_id = $2))))
		ORDER BY 7 DESC, LOWER(wp.title), wp.id LIMIT $4`,
		projectID, itemID, viewerParam(viewer), thunderdome.WikiRunbookMaxRows)
}

// setIncidentRunbooks makes the runbooks the viewer can read that an incident used those named. Those the viewer can't
// read are left as they are. A runbook must be one that is offered for the incident, or already used by it.
func setIncidentRunbooks(ctx context.Context, tx *sql.Tx, projectID string, itemID string, userID string,
	viewer thunderdome.ItemViewer, pageIDs []string,
) error {
	for _, id := range pageIDs {
		var found bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 `+incidentRunbookTables+`
				WHERE wp.id::text = $1 AND `+access.Can("wp", false, "NULLIF($4::text, '')::uuid", "FALSE")+`
					AND (w.project_id = $2 OR EXISTS (SELECT 1 FROM thunderdome.catalog_service_wiki_page l
						WHERE l.page_id = wp.id AND (l.service_id IN (
								SELECT service_id FROM thunderdome.catalog_service_project WHERE project_id = $2)
							OR l.service_id IN (SELECT service_id FROM thunderdome.catalog_service_item WHERE item_id = $3)))
						OR EXISTS (SELECT 1 FROM thunderdome.project_item_incident_runbook u
							WHERE u.page_id = wp.id AND u.incident_id = $3)))`,
			id, projectID, itemID, viewerParam(viewer),
		).Scan(&found); err != nil {
			return fmt.Errorf("check incident runbook error: %w", err)
		}
		if !found {
			return thunderdome.ErrIncidentRunbookInvalid
		}
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_item_incident_runbook u USING thunderdome.wiki_page wp
		WHERE wp.id = u.page_id AND u.incident_id = $1 AND NOT (u.page_id::text = ANY($2::text[]))
			AND `+access.Can("wp", false, "NULLIF($3::text, '')::uuid", "FALSE"), itemID, pageIDs, viewerParam(viewer),
	); err != nil {
		return fmt.Errorf("remove incident runbooks error: %w", err)
	}
	for _, id := range pageIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_incident_runbook (incident_id, page_id, created_by)
			VALUES ($1, $2, NULLIF($3, '')::uuid) ON CONFLICT DO NOTHING`, itemID, id, userID,
		); err != nil {
			return fmt.Errorf("add incident runbook error: %w", err)
		}
	}

	return nil
}
