package workitem

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetSprintSkillGaps gets what a sprint's unfinished items need that is thinly held: in the sprint's team, or for a
// sprint of the whole project among everyone its items can be assigned to
func (s *Service) GetSprintSkillGaps(ctx context.Context, projectID string, sprintID string, viewerID string,
	globalAdmin bool,
) (*thunderdome.SkillGaps, error) {
	sprint, err := s.GetSprint(ctx, projectID, sprintID)
	if err != nil {
		return nil, err
	}
	teamID := ""
	if sprint.TeamID != nil {
		teamID = *sprint.TeamID
	}

	return s.skillGaps(ctx, projectID, "i.sprint_id", sprintID, teamID, viewerID, globalAdmin)
}

// GetReleaseSkillGaps gets what a release's unfinished items need that is thinly held among everyone the project's
// items can be assigned to
func (s *Service) GetReleaseSkillGaps(ctx context.Context, projectID string, releaseID string, viewerID string,
	globalAdmin bool,
) (*thunderdome.SkillGaps, error) {
	if _, err := s.GetRelease(ctx, projectID, releaseID); err != nil {
		return nil, err
	}

	return s.skillGaps(ctx, projectID, "i.release_id", releaseID, "", viewerID, globalAdmin)
}

// skillGaps counts who has each skill needed by the unfinished items whose column is id, only those of the team when
// there is one. People are counted and never named. Only members of the organization see profiles, so anyone else is
// told nothing.
func (s *Service) skillGaps(ctx context.Context, projectID string, column string, id string, teamID string,
	viewerID string, globalAdmin bool,
) (*thunderdome.SkillGaps, error) {
	result := &thunderdome.SkillGaps{Gaps: make([]*thunderdome.SkillGap, 0)}
	organizationID, err := skillOrganization(ctx, s.DB, projectID)
	if err != nil || organizationID == "" {
		return result, err
	}
	if !globalAdmin {
		var member bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.active_organization_user
			WHERE organization_id = $1 AND user_id = $2)`,
			organizationID, viewerID,
		).Scan(&member); err != nil {
			return nil, fmt.Errorf("check skill gap viewer error: %w", err)
		}
		if !member {
			return result, nil
		}
	}
	result.Enabled = true

	users, err := assignableUsers(ctx, s.DB, projectID, nil)
	if err != nil {
		return nil, err
	}
	userIDs := make([]string, len(users))
	for i, user := range users {
		userIDs[i] = user.ID
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT s.id, s.name, s.category, s.status = 'retired', i.id, i.item_key, i.title, held.holders, held.learners
		FROM thunderdome.project_item i
		JOIN thunderdome.item_status st ON st.id = i.status_id AND st.category <> $4
		JOIN thunderdome.project_item_skill k ON k.item_id = i.id
		JOIN thunderdome.organization_skill s ON s.id = k.skill_id AND s.organization_id = $1
		CROSS JOIN LATERAL (
			SELECT COUNT(*) FILTER (WHERE NOT m.learning) AS holders, COUNT(*) FILTER (WHERE m.learning) AS learners
			FROM thunderdome.organization_member_skill m
			JOIN thunderdome.active_organization_user ou
				ON ou.organization_id = m.organization_id AND ou.user_id = m.user_id
			JOIN thunderdome.users u ON u.id = m.user_id AND u.type <> 'GUEST'
			WHERE m.organization_id = $1 AND m.skill_id = s.id AND m.user_id = ANY($5::text[]::uuid[])
				AND `+db.MemberSkillShown+`
				AND ($6 = '' OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu
					WHERE tu.team_id = NULLIF($6, '')::uuid AND tu.user_id = m.user_id))
		) held
		WHERE i.project_id = $2 AND `+column+` = $3 AND i.archived_at IS NULL
		ORDER BY lower(s.name), s.id, i.rank, i.id`,
		organizationID, projectID, id, thunderdome.ItemCategoryDone, userIDs, teamID,
	)
	if err != nil {
		return nil, fmt.Errorf("list skill gaps error: %w", err)
	}
	defer rows.Close()

	var last string
	var gap *thunderdome.SkillGap
	for rows.Next() {
		skill := thunderdome.SkillGap{}
		item := &thunderdome.SkillGapItem{}
		var holders, learners int
		if err := rows.Scan(&skill.ID, &skill.Name, &skill.Category, &skill.Retired, &item.ID, &item.ItemKey,
			&item.Title, &holders, &learners); err != nil {
			return nil, fmt.Errorf("scan skill gap error: %w", err)
		}
		if skill.ID != last {
			last, gap = skill.ID, nil
			result.Needed++
			if skill.Coverage = thunderdome.SkillGapCoverage(holders, learners); skill.Coverage != "" {
				gap = &skill
				result.Gaps = append(result.Gaps, gap)
			}
		}
		if gap != nil {
			gap.Items = append(gap.Items, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list skill gaps error: %w", err)
	}

	return result, nil
}
