package poker

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"go.uber.org/zap"
)

// requireStoryInGame guards the stored procedures that look stories up by ID alone
func (d *Service) requireStoryInGame(pokerID string, storyID string) error {
	var exists bool
	if err := d.DB.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM thunderdome.poker_story WHERE poker_id = $1 AND id = $2);`,
		pokerID, storyID,
	).Scan(&exists); err != nil {
		return fmt.Errorf("poker story lookup query error: %v", err)
	}
	if !exists {
		return errors.New("STORY_NOT_FOUND")
	}

	return nil
}

// voteOpenCondition matches a story (p1) of a game (p) whose votes may currently change: any story while
// an async game is voting before its deadline, otherwise only the story the facilitator has opened, which in an
// affinity game is a card put to a vote in review
const voteOpenCondition = `p.end_time IS NULL AND (p.affinity_phase IS NULL OR p.affinity_phase = 'review') AND (
	(p.async_phase = 'voting' AND (p.voting_deadline IS NULL OR p.voting_deadline > NOW()))
	OR (COALESCE(p.async_phase, 'review') = 'review' AND p1.active AND NOT p.voting_locked))`

// requireVoteAccepted reports a vote change that matched no story open for it
func requireVoteAccepted(result sql.Result) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("poker vote rows affected error: %v", err)
	}
	if rows == 0 {
		return thunderdome.ErrPokerVoteRejected
	}

	return nil
}

// GetStories retrieves stories for given Planning Poker game
func (d *Service) GetStories(pokerID string, userID string) []*thunderdome.Story {
	var stories = make([]*thunderdome.Story, 0)
	var asyncHidden, hideIdentity bool
	var spectators map[string]bool
	storyRows, storiesErr := d.DB.Query(
		`SELECT
			s.id, s.name, s.type, s.reference_id, s.link, s.description, s.acceptance_criteria, s.priority,
			s.points, s.active, s.skipped, s.votestart_time, s.voteend_time, s.votes,
			s.vote_time_extension_sec, s.notes, s.final_rationale, s.needs_info, s.needs_info_note,
			row_number() OVER (ORDER BY s.position ASC) as position,
			s.active OR COALESCE(p.async_phase IN ($2, $3), false) AS hide_votes,
			COALESCE(p.async_phase IN ($2, $3), false) AS async_hide,
			p.hide_voter_identity,
			-- a column the game has since dropped leaves the card unsized
			CASE WHEN s.affinity_column = $5 OR s.affinity_column = ANY(p.point_values_allowed)
				THEN s.affinity_column ELSE '' END,
			s.affinity_contest_moves >= $4
			FROM thunderdome.poker_story s
			JOIN thunderdome.poker p ON p.id = s.poker_id
			WHERE s.poker_id = $1 ORDER BY s.position
		`,
		pokerID, thunderdome.PokerAsyncPhaseSetup, thunderdome.PokerAsyncPhaseVoting,
		thunderdome.PokerAffinityContestMoves, thunderdome.PokerAffinityUnsureColumn,
	)
	if storiesErr == nil {
		defer storyRows.Close()
		for storyRows.Next() {
			var v string
			var referenceID sql.NullString
			var link sql.NullString
			var description sql.NullString
			var acceptanceCriteria sql.NullString
			var hideVotes, asyncHide, hideVoters bool
			var p = &thunderdome.Story{
				Votes:          make([]*thunderdome.Vote, 0),
				PreviousRounds: make([]*thunderdome.StoryRound, 0),
				Active:         false,
				Skipped:        false,
			}
			if err := storyRows.Scan(
				&p.ID, &p.Name, &p.Type, &referenceID, &link, &description, &acceptanceCriteria, &p.Priority,
				&p.Points, &p.Active, &p.Skipped, &p.VoteStartTime, &p.VoteEndTime, &v, &p.VoteTimeExtensionSec, &p.Notes, &p.FinalRationale, &p.NeedsInfo, &p.NeedsInfoNote,
				&p.Position, &hideVotes, &asyncHide, &hideVoters, &p.AffinityColumn, &p.Contested,
			); err != nil {
				d.Logger.Error("get poker stories query error", zap.Error(err),
					zap.String("PokerID", pokerID), zap.String("UserID", userID))
			} else {
				p.ReferenceID = referenceID.String
				p.Link = link.String
				p.Description = description.String
				p.AcceptanceCriteria = acceptanceCriteria.String
				err = json.Unmarshal([]byte(v), &p.Votes)
				if err != nil {
					d.Logger.Error("get poker stories query scan error", zap.Error(err),
						zap.String("PokerID", pokerID), zap.String("UserID", userID))
				}

				// don't send others vote values to client, prevent sneaky devs from peaking at votes
				for i := range p.Votes {
					if hideVotes && p.Votes[i].UserID != userID {
						p.Votes[i].VoteValue = ""
						p.Votes[i].Comment = ""
					}
				}

				// a game hiding voter identity must not tell anyone who cast the votes it reveals
				if hideVoters && !hideVotes {
					if spectators == nil {
						spectators = d.spectatorIDs(pokerID)
					}
					p.Votes = anonymizeVotes(p.Votes, userID, spectators)
				}

				asyncHidden = asyncHide
				hideIdentity = hideVoters
				stories = append(stories, p)
			}
		}
	}

	if hideIdentity && spectators == nil {
		spectators = d.spectatorIDs(pokerID)
	}
	d.attachPreviousRounds(pokerID, userID, asyncHidden, hideIdentity, spectators, stories)

	return stories
}

// spectatorIDs lists the users watching a game, whose votes never count
func (d *Service) spectatorIDs(pokerID string) map[string]bool {
	ids := make(map[string]bool)
	rows, err := d.DB.Query(`SELECT user_id FROM thunderdome.poker_user WHERE poker_id = $1 AND spectator;`, pokerID)
	if err != nil {
		d.Logger.Error("get poker spectators query error", zap.Error(err), zap.String("PokerID", pokerID))
		return ids
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			ids[id] = true
		}
	}
	if err := rows.Err(); err != nil {
		d.Logger.Error("get poker spectators rows error", zap.Error(err), zap.String("PokerID", pokerID))
	}

	return ids
}

// anonymizeVotes strips who cast revealed votes for a game that hides voter identity. Only the caller keeps their
// own ID, spectators' votes never count so they are dropped, and the rest are put in an order that says nothing
// about who voted first.
func anonymizeVotes(votes []*thunderdome.Vote, userID string, spectators map[string]bool) []*thunderdome.Vote {
	kept := make([]*thunderdome.Vote, 0, len(votes))
	for _, v := range votes {
		if v.UserID != userID && spectators[v.UserID] {
			continue
		}
		kept = append(kept, v)
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if kept[i].VoteValue != kept[j].VoteValue {
			return kept[i].VoteValue < kept[j].VoteValue
		}
		return kept[i].Comment < kept[j].Comment
	})
	for i, v := range kept {
		if userID == "" || v.UserID != userID {
			v.UserID = fmt.Sprintf("anonymous-%d", i+1)
		}
	}

	return kept
}

// CreateStory adds a new story to the game
func (d *Service) CreateStory(pokerID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) ([]*thunderdome.Story, error) {
	d.createStory(pokerID, name, storyType, referenceID, link, description, acceptanceCriteria, priority)

	return d.GetStories(pokerID, ""), nil
}

// CreateStoryboardStory adds a story imported from a storyboard. When that one has a work item the user can open, the
// new story is linked to it too. It takes that one's wiki pages, diagrams and sketchboards when the user belongs to
// the storyboard.
func (d *Service) CreateStoryboardStory(ctx context.Context, pokerID string, storyboardStoryID string, userID string, name string,
	storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32,
) ([]*thunderdome.Story, error) {
	storyID := d.createStory(pokerID, name, storyType, referenceID, link, description, acceptanceCriteria, priority)
	if storyID != "" {
		if _, err := d.DB.ExecContext(ctx,
			`INSERT INTO thunderdome.poker_story_item (story_id, item_id)
			SELECT $1, i.id FROM thunderdome.session_work_item w
			JOIN thunderdome.project_item i ON i.id = w.item_id
			JOIN thunderdome.project ON project.id = i.project_id
			JOIN thunderdome.users u ON u.id = $3
			WHERE w.storyboard_story_id = $2 AND (u.type = 'ADMIN' OR `+project.VisibleTo("u.id")+`)`,
			storyID, storyboardStoryID, userID,
		); err != nil {
			d.Logger.Error("link imported storyboard story item error", zap.Error(err),
				zap.String("PokerID", pokerID), zap.String("StoryID", storyID))
		}
		if _, err := d.DB.ExecContext(ctx,
			`INSERT INTO thunderdome.session_link
				(poker_story_id, wiki_page_id, diagram_id, sketchboard_id, created_by, created_at)
			SELECT $1, l.wiki_page_id, l.diagram_id, l.sketchboard_id, l.created_by, l.created_at
			FROM thunderdome.session_link l
			JOIN thunderdome.storyboard_story s ON s.id = l.storyboard_story_id
			JOIN thunderdome.storyboard b ON b.id = s.storyboard_id
			WHERE s.id = $2 AND (NOT s.hidden OR s.author_id = $3)
				AND (b.owner_id = $3
					OR EXISTS (SELECT 1 FROM thunderdome.storyboard_user u WHERE u.storyboard_id = b.id AND u.user_id = $3)
					OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = b.team_id AND tu.user_id = $3))`,
			storyID, storyboardStoryID, userID,
		); err != nil {
			d.Logger.Error("copy imported storyboard story links error", zap.Error(err),
				zap.String("PokerID", pokerID), zap.String("StoryID", storyID))
		}
	}

	return d.GetStories(pokerID, ""), nil
}

// createStory adds the story, returning its ID, or nothing when it couldn't be added
func (d *Service) createStory(pokerID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) string {
	sanitizedDescription := d.HTMLSanitizerPolicy.Sanitize(description)
	sanitizedAcceptanceCriteria := d.HTMLSanitizerPolicy.Sanitize(acceptanceCriteria)
	// default priority should be 99 for sort order purposes
	if priority == 0 {
		priority = 99
	}
	var storyID string
	if err := d.DB.QueryRow(
		`INSERT INTO thunderdome.poker_story (
		poker_id, name, type, reference_id, link, description, acceptance_criteria, priority, position)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, (
      coalesce(
        (select max(position) from thunderdome.poker_story where poker_id = $1),
        -1
      ) + 1
    )) RETURNING id;`,
		pokerID, name, storyType, referenceID, link, sanitizedDescription, sanitizedAcceptanceCriteria, priority,
	).Scan(&storyID); err != nil {
		d.Logger.Error("error creating poker story", zap.Error(err),
			zap.String("PokerID", pokerID), zap.String("Name", name))
	} else {
		d.recordStoryImages(context.Background(), storyID, sanitizedDescription, sanitizedAcceptanceCriteria)
	}

	return storyID
}

// ActivateStoryVoting sets the story by ID to active, wipes any previous votes/points, and disables votingLock
func (d *Service) ActivateStoryVoting(pokerID string, storyID string) ([]*thunderdome.Story, error) {
	if _, err := d.requireLiveControls(pokerID); err != nil {
		return nil, err
	}
	if err := d.requireStoryInGame(pokerID, storyID); err != nil {
		return nil, err
	}
	// time added to an earlier vote on the story, and the reason for its old points, don't carry over
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.poker_story SET vote_time_extension_sec = 0, final_rationale = '' WHERE poker_id = $1 AND id = $2;`,
		pokerID, storyID,
	); err != nil {
		return nil, fmt.Errorf("poker reset vote time extension query error: %v", err)
	}
	if _, err := d.DB.Exec(
		`CALL thunderdome.poker_story_activate($1, $2);`, pokerID, storyID,
	); err != nil {
		d.Logger.Error("CALL thunderdome.poker_story_activate error", zap.Error(err),
			zap.String("PokerID", pokerID), zap.String("StoryID", storyID))
	}

	stories := d.GetStories(pokerID, "")

	return stories, nil
}

// SetVote sets a users vote for the story, only while voting is open and with a value allowed by the game
func (d *Service) SetVote(pokerID string, userID string, storyID string, voteValue string) (Stories []*thunderdome.Story, allUsersVoted bool, err error) {
	result, err := d.DB.Exec(
		`UPDATE thunderdome.poker_story p1
		SET votes = (
			SELECT COALESCE(jsonb_agg(v ORDER BY ord), '[]'::jsonb) FROM (
				-- a changed vote keeps its reason
				SELECT CASE WHEN e->>'warriorId' = $2::TEXT THEN jsonb_set(e, '{vote}', to_jsonb($3::TEXT)) ELSE e END AS v, ord
				FROM jsonb_array_elements(COALESCE(p1.votes, '[]'::jsonb)) WITH ORDINALITY AS t(e, ord)
				UNION ALL
				SELECT jsonb_build_object('warriorId', $2::TEXT, 'vote', $3::TEXT), 1000000
				WHERE NOT EXISTS (
					SELECT 1 FROM jsonb_array_elements(COALESCE(p1.votes, '[]'::jsonb)) x WHERE x->>'warriorId' = $2::TEXT)
			) votes_with
		)
		FROM thunderdome.poker p
		WHERE p1.id = $1 AND p1.poker_id = $4 AND p.id = p1.poker_id
			AND `+voteOpenCondition+`
			AND $3::TEXT = ANY(p.point_values_allowed);`,
		storyID, userID, voteValue, pokerID)
	if err != nil {
		return nil, false, fmt.Errorf("poker set vote query error: %v", err)
	}
	if err := requireVoteAccepted(result); err != nil {
		return nil, false, err
	}

	stories := d.GetStories(pokerID, "")
	activeUsers := d.GetActiveUsers(pokerID)

	// determine if all active users have voted on the live story, async voting never finishes on its own
	allVoted := false
	for _, story := range stories {
		if story.ID == storyID && story.Active {
			allVoted = true
			activePlanVoters := make(map[string]bool)

			for _, vote := range story.Votes {
				activePlanVoters[vote.UserID] = true
			}
			for _, war := range activeUsers {
				if _, UserVoted := activePlanVoters[war.ID]; !UserVoted && !war.Spectator {
					allVoted = false
					break
				}
			}
			break
		}
	}

	// the game decides whether voting finishes on its own, never the voter
	if allVoted {
		if err := d.DB.QueryRow(
			`SELECT COALESCE(auto_finish_voting, FALSE) FROM thunderdome.poker WHERE id = $1;`, pokerID,
		).Scan(&allVoted); err != nil {
			return nil, false, fmt.Errorf("poker set vote auto finish query error: %v", err)
		}
	}

	return stories, allVoted, nil
}

// RetractVote removes a users vote for the story
func (d *Service) RetractVote(pokerID string, userID string, storyID string) ([]*thunderdome.Story, error) {
	result, err := d.DB.Exec(
		`UPDATE thunderdome.poker_story p1
		SET votes = (
			SELECT COALESCE(jsonb_agg(e ORDER BY ord), '[]'::jsonb)
			FROM jsonb_array_elements(COALESCE(p1.votes, '[]'::jsonb)) WITH ORDINALITY AS t(e, ord)
			WHERE e->>'warriorId' != $2
		)
		FROM thunderdome.poker p
		WHERE p1.id = $1 AND p1.poker_id = $3 AND p.id = p1.poker_id
			AND `+voteOpenCondition+`;
    `, storyID, userID, pokerID)
	if err != nil {
		return nil, fmt.Errorf("poker retract vote query error: %v", err)
	}
	if err := requireVoteAccepted(result); err != nil {
		return nil, err
	}

	stories := d.GetStories(pokerID, "")

	return stories, nil
}

// EndStoryVoting sets story to active: false
func (d *Service) EndStoryVoting(pokerID string, storyID string) ([]*thunderdome.Story, error) {
	if err := d.requireEndableVoting(pokerID, storyID); err != nil {
		return nil, err
	}
	if _, err := d.DB.Exec(
		`CALL thunderdome.poker_plan_voting_stop($1, $2);`, pokerID, storyID); err != nil {
		d.Logger.Error("CALL thunderdome.poker_plan_voting_stop error", zap.Error(err),
			zap.String("PokerID", pokerID), zap.String("StoryID", storyID))
	}

	stories := d.GetStories(pokerID, "")

	return stories, nil
}

// timedVoteCondition matches the open story (s) of a live game, or of an affinity game in review, that has a vote timer
const timedVoteCondition = `s.id = $1 AND s.poker_id = $2 AND p.id = s.poker_id AND s.active
	AND NOT p.voting_locked AND p.end_time IS NULL AND p.async_phase IS NULL
	AND (p.affinity_phase IS NULL OR p.affinity_phase = 'review') AND p.vote_time_limit_sec > 0`

// voteTimeoutGraceSec allows for the facilitator's clock running ahead of the database clock
const voteTimeoutGraceSec = 15

// ExtendVoteTime gives live voting on the open story more time
func (d *Service) ExtendVoteTime(pokerID string, storyID string, seconds int) ([]*thunderdome.Story, error) {
	// GREATEST keeps time that already ran out from being deducted from the extension
	result, err := d.DB.Exec(
		`UPDATE thunderdome.poker_story s
		SET updated_date = NOW(),
			vote_time_extension_sec = GREATEST(s.vote_time_extension_sec,
				CEIL(EXTRACT(EPOCH FROM NOW() - s.votestart_time))::int - p.vote_time_limit_sec) + $3
		FROM thunderdome.poker p
		WHERE `+timedVoteCondition+`;`,
		storyID, pokerID, seconds)
	if err != nil {
		return nil, fmt.Errorf("poker extend vote time query error: %v", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("poker extend vote time rows affected error: %v", err)
	}
	if rows == 0 {
		return nil, thunderdome.ErrPokerVoteNotTimed
	}

	return d.GetStories(pokerID, ""), nil
}

// VoteTimeExpired reports whether voting on the story should now finish because its time ran out
func (d *Service) VoteTimeExpired(pokerID string, storyID string) (bool, error) {
	var expired bool
	if err := d.DB.QueryRow(
		`SELECT EXISTS (
			SELECT 1 FROM thunderdome.poker_story s, thunderdome.poker p
			WHERE `+timedVoteCondition+` AND p.vote_time_auto_end
				AND NOW() >= s.votestart_time
					+ make_interval(secs => p.vote_time_limit_sec + s.vote_time_extension_sec - $3)
		);`,
		storyID, pokerID, voteTimeoutGraceSec,
	).Scan(&expired); err != nil {
		return false, fmt.Errorf("poker vote time expired query error: %v", err)
	}

	return expired, nil
}

// SkipStory sets story to active: false and unsets games activeStoryId
func (d *Service) SkipStory(pokerID string, storyID string) ([]*thunderdome.Story, error) {
	if _, err := d.requireLiveControls(pokerID); err != nil {
		return nil, err
	}
	if err := d.requireStoryInGame(pokerID, storyID); err != nil {
		return nil, err
	}
	if _, err := d.DB.Exec(
		`WITH story AS (
			UPDATE thunderdome.poker_story
			SET updated_date = NOW(), active = false, skipped = true, voteend_time = NOW()
			WHERE poker_id = $1 AND id = $2
		)
		UPDATE thunderdome.poker
		SET updated_date = NOW(), last_active = NOW(), voting_locked = true, active_story_id = NULL
		WHERE id = $1;`,
		pokerID, storyID); err != nil {
		return nil, fmt.Errorf("poker skip story query error: %v", err)
	}

	stories := d.GetStories(pokerID, "")

	return stories, nil
}

// UpdateStory updates the story by ID
func (d *Service) UpdateStory(pokerID string, storyID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) ([]*thunderdome.Story, error) {
	sanitizedDescription := d.HTMLSanitizerPolicy.Sanitize(description)
	sanitizedAcceptanceCriteria := d.HTMLSanitizerPolicy.Sanitize(acceptanceCriteria)
	// default priority should be 99 for sort order purposes
	if priority == 0 {
		priority = 99
	}
	// set PlanID to true
	if result, err := d.DB.Exec(
		`UPDATE thunderdome.poker_story
    SET
        updated_date = NOW(),
        name = $2,
        type = $3,
        reference_id = $4,
        link = $5,
        description = $6,
        acceptance_criteria = $7,
        priority = $8
    WHERE id = $1 AND poker_id = $9;`,
		storyID, name, storyType, referenceID, link, sanitizedDescription, sanitizedAcceptanceCriteria, priority, pokerID); err != nil {
		d.Logger.Error("error getting poker story", zap.Error(err),
			zap.String("PokerID", pokerID), zap.String("StoryID", storyID))
	} else if count, countErr := result.RowsAffected(); countErr == nil && count > 0 {
		d.recordStoryImages(context.Background(), storyID, sanitizedDescription, sanitizedAcceptanceCriteria)
	}

	stories := d.GetStories(pokerID, "")

	return stories, nil
}

// DeleteStory removes a story from the current game by ID
func (d *Service) DeleteStory(pokerID string, storyID string) ([]*thunderdome.Story, error) {
	if err := d.requireStoryInGame(pokerID, storyID); err != nil {
		return nil, err
	}
	if _, err := d.DB.Exec(
		`CALL thunderdome.poker_story_delete($1, $2);`, pokerID, storyID); err != nil {
		d.Logger.Error("CALL thunderdome.poker_story_delete error", zap.Error(err),
			zap.String("PokerID", pokerID), zap.String("StoryID", storyID))
	}

	stories := d.GetStories(pokerID, "")

	return stories, nil
}

// ArrangeStory sets the position of the story relative to the story it's being placed before
func (d *Service) ArrangeStory(pokerID string, storyID string, beforeStoryID string) ([]*thunderdome.Story, error) {
	if beforeStoryID == "" {
		_, err := d.DB.Exec(`UPDATE thunderdome.poker_story SET
			position = (SELECT max(position) FROM thunderdome.poker_story WHERE poker_id = $1) + 1
			WHERE id = $2 AND poker_id = $1;`,
			pokerID, storyID)
		if err != nil {
			d.Logger.Error("poker ArrangeStory get beforeStoryId error", zap.Error(err),
				zap.String("PokerID", pokerID), zap.String("StoryID", storyID))
		}
	} else {
		_, err := d.DB.Exec(
			`UPDATE thunderdome.poker_story SET position = (
			  -- find position of item referenced in before argument (default to 0)
			  with "before_position" as (
				select coalesce(
				  (select "position" from thunderdome.poker_story where id = $3 and poker_id = $1),
				  -- in case item was not found, use last item in list and add 1 to add item to end of list
				  (select max("position") + 1 from thunderdome.poker_story where poker_id = $1),
				  -- in case no item exists, use 0
				  0
				) as "position"
			  ),
			  -- find position of previous item relative to "before item"
			  "before_prev_position" as (
				select coalesce(
				  (
					select w."position"
					from thunderdome.poker_story w, "before_position" b
					where
					  w.poker_id = $1 and
					  -- positions may not be integers, so we cannot simply deduct 1
					  -- this is why we find the first item with a smaller position
					  w."position" < b."position"
					order by "position" desc limit 1
				  ),
				  -- in case previous position does not exist (before item was first in list), simply deduct 1
				  (select b.position - 1 from "before_position" b)
				) as "position"
			  )
			  -- average both positions to fit new row into gap
			  select (b.position + p.position) / 2
			  from "before_position" b, "before_prev_position" p
			) WHERE id = $2 AND poker_id = $1;`,
			pokerID, storyID, beforeStoryID)
		if err != nil {
			d.Logger.Error("poker ArrangeStory error", zap.Error(err),
				zap.String("PokerID", pokerID), zap.String("StoryID", storyID),
				zap.String("BeforeStoryID", beforeStoryID))
		}
	}

	stories := d.GetStories(pokerID, "")

	return stories, nil
}

// FinalizeStory sets story to active: false and updates the points
func (d *Service) FinalizeStory(pokerID string, storyID string, points string) ([]*thunderdome.Story, error) {
	async, err := d.requireLiveControls(pokerID)
	if err != nil {
		return nil, err
	}
	if err := d.requireStoryInGame(pokerID, storyID); err != nil {
		return nil, err
	}
	if async {
		// any story can be pointed during review, which mustn't close a revote on another story
		if _, err := d.DB.Exec(
			`WITH story AS (
				UPDATE thunderdome.poker_story SET points = $3, active = false, updated_date = NOW()
				WHERE poker_id = $1 AND id = $2
			)
			UPDATE thunderdome.poker SET
				voting_locked = voting_locked OR active_story_id IS NOT DISTINCT FROM $2,
				active_story_id = NULLIF(active_story_id, $2),
				updated_date = NOW(), last_active = NOW()
			WHERE id = $1;`,
			pokerID, storyID, points); err != nil {
			return nil, fmt.Errorf("poker async story finalize query error: %v", err)
		}
	} else if _, err := d.DB.Exec(
		`CALL thunderdome.poker_story_finalize($1, $2, $3);`, pokerID, storyID, points); err != nil {
		d.Logger.Error("CALL thunderdome.poker_story_finalize error", zap.Error(err),
			zap.String("PokerID", pokerID),
			zap.String("StoryID", storyID),
			zap.String("Points", points))
	}

	stories := d.GetStories(pokerID, "")

	return stories, nil
}

// attachPreviousRounds adds the rounds kept by earlier revotes to their stories, hiding other users' values
// while an async game's votes are still secret
func (d *Service) attachPreviousRounds(pokerID string, userID string, hideOthers bool, hideIdentity bool, spectators map[string]bool, stories []*thunderdome.Story) {
	if len(stories) == 0 {
		return
	}
	rows, err := d.DB.Query(
		`SELECT r.story_id, r.round, r.votes, r.votestart_time, r.voteend_time
		FROM thunderdome.poker_story_round r
		JOIN thunderdome.poker_story s ON s.id = r.story_id
		WHERE s.poker_id = $1 ORDER BY r.story_id, r.round;`, pokerID)
	if err != nil {
		d.Logger.Error("get poker story rounds query error", zap.Error(err), zap.String("PokerID", pokerID))
		return
	}
	defer rows.Close()

	byStory := make(map[string]*thunderdome.Story, len(stories))
	for _, s := range stories {
		byStory[s.ID] = s
	}
	for rows.Next() {
		var storyID, votes string
		var startTime, endTime sql.NullTime
		round := &thunderdome.StoryRound{Votes: make([]*thunderdome.Vote, 0)}
		if err := rows.Scan(&storyID, &round.Round, &votes, &startTime, &endTime); err != nil {
			d.Logger.Error("get poker story rounds scan error", zap.Error(err), zap.String("PokerID", pokerID))
			continue
		}
		if err := json.Unmarshal([]byte(votes), &round.Votes); err != nil {
			d.Logger.Error("get poker story rounds votes error", zap.Error(err), zap.String("PokerID", pokerID))
			continue
		}
		round.VoteStartTime = startTime.Time
		round.VoteEndTime = endTime.Time
		for _, v := range round.Votes {
			if hideOthers && v.UserID != userID {
				v.VoteValue = ""
				v.Comment = ""
			}
		}
		if hideIdentity {
			round.Votes = anonymizeVotes(round.Votes, userID, spectators)
		}
		if story, ok := byStory[storyID]; ok {
			story.PreviousRounds = append(story.PreviousRounds, round)
		}
	}
	if err := rows.Err(); err != nil {
		d.Logger.Error("get poker story rounds rows error", zap.Error(err), zap.String("PokerID", pokerID))
	}
}

// SetVoteComment gives the user's vote on the story a reason, or clears it with an empty one, while voting is open
func (d *Service) SetVoteComment(pokerID string, userID string, storyID string, comment string) ([]*thunderdome.Story, error) {
	comment = strings.TrimSpace(comment)
	if utf8.RuneCountInString(comment) > thunderdome.PokerVoteCommentMaxLength {
		return nil, thunderdome.ErrPokerTextTooLong
	}
	result, err := d.DB.Exec(
		`UPDATE thunderdome.poker_story p1
		SET votes = (
			SELECT jsonb_agg(CASE
				WHEN e->>'warriorId' <> $2::TEXT THEN e
				WHEN $3::TEXT = '' THEN e - 'comment'
				ELSE jsonb_set(e, '{comment}', to_jsonb($3::TEXT)) END ORDER BY ord)
			FROM jsonb_array_elements(p1.votes) WITH ORDINALITY AS t(e, ord)
		)
		FROM thunderdome.poker p
		WHERE p1.id = $1 AND p1.poker_id = $4 AND p.id = p1.poker_id
			AND `+voteOpenCondition+`
			AND p1.votes @> jsonb_build_array(jsonb_build_object('warriorId', $2::TEXT));`,
		storyID, userID, comment, pokerID)
	if err != nil {
		return nil, fmt.Errorf("poker set vote comment query error: %v", err)
	}
	if err := requireVoteAccepted(result); err != nil {
		return nil, err
	}

	return d.GetStories(pokerID, ""), nil
}

// SetStoryNotes saves the facilitator's discussion notes on a story, as sanitized rich text
func (d *Service) SetStoryNotes(pokerID string, storyID string, notes string) ([]*thunderdome.Story, error) {
	notes = d.HTMLSanitizerPolicy.Sanitize(notes)
	if utf8.RuneCountInString(notes) > thunderdome.PokerStoryNotesMaxLength {
		return nil, thunderdome.ErrPokerTextTooLong
	}
	if err := d.requireStoryInGame(pokerID, storyID); err != nil {
		return nil, err
	}
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.poker_story SET notes = $3, updated_date = NOW() WHERE poker_id = $1 AND id = $2;`,
		pokerID, storyID, notes,
	); err != nil {
		return nil, fmt.Errorf("poker set story notes query error: %v", err)
	}

	return d.GetStories(pokerID, ""), nil
}

// SetStoryNeedsInfo marks a story as needing more information, or clears the mark, with a note on what is missing
func (d *Service) SetStoryNeedsInfo(pokerID string, storyID string, needsInfo bool, note string) ([]*thunderdome.Story, error) {
	note = strings.TrimSpace(note)
	if !needsInfo {
		note = ""
	}
	if utf8.RuneCountInString(note) > thunderdome.PokerNeedsInfoNoteMaxLength {
		return nil, thunderdome.ErrPokerTextTooLong
	}
	if err := d.requireStoryInGame(pokerID, storyID); err != nil {
		return nil, err
	}
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.poker_story SET needs_info = $3, needs_info_note = $4, updated_date = NOW() WHERE poker_id = $1 AND id = $2;`,
		pokerID, storyID, needsInfo, note,
	); err != nil {
		return nil, fmt.Errorf("poker set story needs info query error: %v", err)
	}

	return d.GetStories(pokerID, ""), nil
}

// SetFinalRationale saves why a story was given its points
func (d *Service) SetFinalRationale(pokerID string, storyID string, rationale string) ([]*thunderdome.Story, error) {
	rationale = strings.TrimSpace(rationale)
	if utf8.RuneCountInString(rationale) > thunderdome.PokerFinalRationaleMaxLength {
		return nil, thunderdome.ErrPokerTextTooLong
	}
	if err := d.requireStoryInGame(pokerID, storyID); err != nil {
		return nil, err
	}
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.poker_story SET final_rationale = $3, updated_date = NOW() WHERE poker_id = $1 AND id = $2;`,
		pokerID, storyID, rationale,
	); err != nil {
		return nil, fmt.Errorf("poker set final rationale query error: %v", err)
	}

	return d.GetStories(pokerID, ""), nil
}
