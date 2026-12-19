package retro

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// followThroughActionsSQL selects the actions of a team's retros as a, with whether each is done and whether the team
// held a retro after the one it came from. $1 is the team, $2 whether a done work item makes an action done and $3 a
// retro to leave out, empty for none.
const followThroughActionsSQL = `a AS (
	SELECT ra.id, ra.retro_id, ra.content, ra.created_date, ra.due_date, r.name AS retro_name,
		(ra.completed OR ($2::boolean AND EXISTS (
			SELECT 1 FROM thunderdome.session_work_item swi
			JOIN thunderdome.project_item pi ON pi.id = swi.item_id
			JOIN thunderdome.item_status st ON st.id = pi.status_id
			WHERE swi.retro_action_id = ra.id AND st.category = 'done' AND NOT st.not_delivered
		))) AS done,
		EXISTS (SELECT 1 FROM thunderdome.retro nr WHERE nr.team_id = r.team_id AND nr.created_date > r.created_date) AS later
	FROM thunderdome.retro_action ra
	JOIN thunderdome.retro r ON r.id = ra.retro_id
	WHERE r.team_id = $1 AND ($3::text = '' OR ra.retro_id::text <> $3::text)
)`

func (d *Service) followThroughPeople(raw string) ([]*thunderdome.RetroFollowThroughPerson, error) {
	people := make([]*thunderdome.RetroFollowThroughPerson, 0)
	if err := json.Unmarshal([]byte(raw), &people); err != nil {
		return nil, err
	}
	for _, p := range people {
		p.GravatarHash = db.CreateGravatarHash(p.ID)
	}

	return people, nil
}

// GetTeamRetroFollowThrough reports what became of the actions of a team's retros. It only reads.
func (d *Service) GetTeamRetroFollowThrough(ctx context.Context, teamID string,
	query thunderdome.RetroFollowThroughQuery,
) (thunderdome.RetroFollowThrough, error) {
	report := thunderdome.RetroFollowThrough{
		Retros:     make([]*thunderdome.RetroFollowThroughPoint, 0),
		Open:       make([]*thunderdome.RetroFollowThroughAction, 0),
		People:     make([]*thunderdome.RetroFollowThroughPerson, 0),
		OpenRetros: make([]*thunderdome.RetroFollowThroughRetro, 0),
	}
	limit := query.Limit
	if limit < 1 || limit > thunderdome.RetroFollowThroughMaxLimit {
		limit = thunderdome.RetroFollowThroughDefaultLimit
	}

	rows, err := d.DB.QueryContext(ctx,
		`WITH `+followThroughActionsSQL+`
		SELECT r.id, r.name, r.created_date, COUNT(a.id), COUNT(a.id) FILTER (WHERE a.done),
			COUNT(a.id) FILTER (WHERE NOT a.done AND a.later),
			COUNT(a.id) FILTER (WHERE NOT a.done AND a.due_date < CURRENT_DATE)
		FROM (
			SELECT id, name, created_date FROM thunderdome.retro
			WHERE team_id = $1 AND phase = 'completed' AND ($3::text = '' OR id::text <> $3::text)
			ORDER BY created_date DESC LIMIT $4
		) r
		LEFT JOIN a ON a.retro_id = r.id
		GROUP BY r.id, r.name, r.created_date
		ORDER BY r.created_date ASC;`, teamID, query.CountWorkItems, query.ExcludeRetroID, limit)
	if err != nil {
		return report, fmt.Errorf("get team retro follow through query error: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		p := &thunderdome.RetroFollowThroughPoint{}
		if err := rows.Scan(&p.RetroID, &p.Name, &p.Date, &p.Created, &p.Completed, &p.CarriedOver, &p.Overdue); err != nil {
			return report, fmt.Errorf("get team retro follow through scan error: %v", err)
		}
		report.Summary.Created += p.Created
		report.Summary.Completed += p.Completed
		report.Retros = append(report.Retros, p)
	}
	if err := rows.Err(); err != nil {
		return report, fmt.Errorf("get team retro follow through rows error: %v", err)
	}

	if err := d.DB.QueryRowContext(ctx,
		`WITH `+followThroughActionsSQL+`
		SELECT COUNT(*) FILTER (WHERE NOT done), COUNT(*) FILTER (WHERE NOT done AND later),
			COUNT(*) FILTER (WHERE NOT done AND due_date < CURRENT_DATE)
		FROM a;`, teamID, query.CountWorkItems, query.ExcludeRetroID,
	).Scan(&report.Summary.Open, &report.Summary.CarriedOver, &report.Summary.Overdue); err != nil {
		return report, fmt.Errorf("get team retro follow through summary error: %v", err)
	}

	// the filters are optional, an empty one matches everything
	openRows, err := d.DB.QueryContext(ctx,
		`WITH `+followThroughActionsSQL+`
		SELECT a.id, a.retro_id, a.retro_name, a.content, COALESCE(to_char(a.due_date, 'YYYY-MM-DD'), ''),
			COALESCE(a.due_date < CURRENT_DATE, false), GREATEST(0, CURRENT_DATE - a.created_date::date), a.later,
			COALESCE((SELECT json_agg(json_build_object('id', u.id, 'name', u.name, 'avatar', u.avatar,
				'disabled', EXISTS (SELECT 1 FROM thunderdome.retro dr WHERE dr.id = a.retro_id
					AND `+db.SessionDisabled("retro", "dr", "u.id")+`)) ORDER BY u.name, u.id)
				FROM thunderdome.retro_action_assignee t JOIN thunderdome.users u ON u.id = t.user_id
				WHERE t.action_id = a.id), '[]'),
			COUNT(*) OVER ()
		FROM a
		WHERE NOT a.done
			AND ($4::text = '' OR a.retro_id::text = $4::text)
			AND ($5::text = '' OR EXISTS (SELECT 1 FROM thunderdome.retro_action_assignee f
				WHERE f.action_id = a.id AND f.user_id::text = $5::text))
		ORDER BY a.created_date ASC, a.id
		LIMIT $6;`, teamID, query.CountWorkItems, query.ExcludeRetroID, query.RetroID, query.AssigneeID,
		thunderdome.RetroFollowThroughMaxOpen)
	if err != nil {
		return report, fmt.Errorf("get team retro follow through open query error: %v", err)
	}
	defer openRows.Close()
	for openRows.Next() {
		a := &thunderdome.RetroFollowThroughAction{}
		var assignees string
		if err := openRows.Scan(&a.ID, &a.RetroID, &a.RetroName, &a.Content, &a.DueDate, &a.Overdue, &a.AgeDays,
			&a.CarriedOver, &assignees, &report.OpenTotal); err != nil {
			return report, fmt.Errorf("get team retro follow through open scan error: %v", err)
		}
		if a.Assignees, err = d.followThroughPeople(assignees); err != nil {
			return report, fmt.Errorf("get team retro follow through assignees error: %v", err)
		}
		report.Open = append(report.Open, a)
	}
	if err := openRows.Err(); err != nil {
		return report, fmt.Errorf("get team retro follow through open rows error: %v", err)
	}

	// what the list can be narrowed to is taken from every open action, not the narrowed list
	optRows, err := d.DB.QueryContext(ctx,
		`WITH `+followThroughActionsSQL+`
		SELECT 'retro', a.retro_id::text, a.retro_name, ''
		FROM a WHERE NOT a.done GROUP BY a.retro_id, a.retro_name
		UNION ALL
		SELECT 'person', u.id::text, u.name, COALESCE(u.avatar, '')
		FROM a JOIN thunderdome.retro_action_assignee t ON t.action_id = a.id
		JOIN thunderdome.users u ON u.id = t.user_id
		WHERE NOT a.done GROUP BY u.id, u.name, u.avatar
		ORDER BY 1, 3, 2;`, teamID, query.CountWorkItems, query.ExcludeRetroID)
	if err != nil {
		return report, fmt.Errorf("get team retro follow through options query error: %v", err)
	}
	defer optRows.Close()
	for optRows.Next() {
		var kind, id, name, avatar string
		if err := optRows.Scan(&kind, &id, &name, &avatar); err != nil {
			return report, fmt.Errorf("get team retro follow through options scan error: %v", err)
		}
		if kind == "retro" {
			report.OpenRetros = append(report.OpenRetros, &thunderdome.RetroFollowThroughRetro{ID: id, Name: name})
		} else {
			report.People = append(report.People, &thunderdome.RetroFollowThroughPerson{
				ID: id, Name: name, Avatar: avatar, GravatarHash: db.CreateGravatarHash(id),
			})
		}
	}
	if err := optRows.Err(); err != nil {
		return report, fmt.Errorf("get team retro follow through options rows error: %v", err)
	}

	return report, nil
}
