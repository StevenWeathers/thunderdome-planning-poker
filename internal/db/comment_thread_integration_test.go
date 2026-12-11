package db_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// threadComment is a comment as each surface lists it
type threadComment struct {
	ID        string  `json:"id"`
	ParentID  *string `json:"parent_id"`
	UserID    string  `json:"user_id"`
	Comment   string  `json:"comment"`
	Reactions []struct {
		ID     string `json:"id"`
		UserID string `json:"user_id"`
	} `json:"reactions"`
}

// threadPeople are those who write, read and moderate the comments, all on one team
type threadPeople struct {
	team, author, teammate, facilitator, admin, viewer string
}

// threadFixture is a scope with two things in it to comment on, and how its surface is written and read
type threadFixture struct {
	target, other string
	add           func(userID string, target string, html string, parentID string) error
	edit          func(userID string, commentID string, html string) error
	remove        func(userID string, commentID string) error
	react         func(userID string, commentID string, reaction string) error
	unreact       func(userID string, reactionID string) error
	comments      func(target string) []threadComment
	// moderates tells a page whether the user may change anyone's comments; nil where no page asks
	moderates func(userID string) (bool, error)
	// deny makes it so a user may not write there, giving who; nil when the surface lets anyone who reached it write
	deny func() string
}

// threadErrors are the errors a surface gives for those of the comment thread
type threadErrors struct {
	invalid, parent, targetMissing, notAllowed, notFound, notModerator, reactionNotFound error
}

// asThread reads the comments of any surface as threadComments
func asThread[T any](t *testing.T, comments []T) []threadComment {
	t.Helper()
	data, err := json.Marshal(comments)
	require.NoError(t, err)
	result := make([]threadComment, 0)
	require.NoError(t, json.Unmarshal(data, &result))

	return result
}

// TestCommentThreads checks the rules every comment thread keeps, on retro items, retro actions, storyboard stories
// and check-ins alike: what a comment may say, how replies nest, reactions, who may change a comment and who is told.
func TestCommentThreads(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	policy := sanitize.RichTextPolicy()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: policy}
	storyboards := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: policy}
	checkins := &team.CheckinService{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: policy}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }

	member := func(t *testing.T, teamID string, name string, role string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, type, email, verified) VALUES ($1, 'REGISTERED', $2, true)
			RETURNING id`, name, fmt.Sprintf("%s-%s@example.com", name, teamID))
		insertID(t, d, `INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3) RETURNING user_id`,
			teamID, id, role)
		return id
	}
	// each surface gets its own team, so who is told on one is not mixed up with another
	people := func(t *testing.T) threadPeople {
		teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('threads') RETURNING id`)
		return threadPeople{
			team: teamID, author: member(t, teamID, "author", "MEMBER"), teammate: member(t, teamID, "teammate", "MEMBER"),
			facilitator: member(t, teamID, "facilitator", "MEMBER"), admin: member(t, teamID, "admin", "ADMIN"),
			viewer: member(t, teamID, "viewer", "VIEWER"),
		}
	}
	templateID := insert(`SELECT id FROM thunderdome.retro_template LIMIT 1`)
	days := 0
	newRetro := func(t *testing.T, p threadPeople) string {
		t.Helper()
		// whoever creates a retro facilitates it
		created, err := retros.CreateRetro(ctx, p.facilitator, p.team, "threads", "", "", 3, "visible",
			false, false, false, true, templateID, thunderdome.RetroFlowSettings{})
		require.NoError(t, err)

		return created.ID
	}

	surfaces := []struct {
		name        string
		facilitated bool // whether a facilitator moderates, as there is none of a check-in
		mentioned   string
		replied     string
		errs        threadErrors
		setup       func(t *testing.T, p threadPeople) threadFixture
	}{
		{
			name: "retro item", facilitated: true,
			mentioned: thunderdome.NotificationTypeRetroMentioned, replied: thunderdome.NotificationTypeRetroReply,
			errs: threadErrors{
				invalid: thunderdome.ErrRetroCommentInvalid, parent: thunderdome.ErrRetroCommentParentInvalid,
				targetMissing: thunderdome.ErrRetroItemNotAllowed, notAllowed: thunderdome.ErrRetroItemNotAllowed,
				notFound:     fmt.Errorf("RETRO_ITEM_COMMENT_NOT_FOUND"),
				notModerator: fmt.Errorf("COMMENT_CHANGE_NOT_ALLOWED"), reactionNotFound: fmt.Errorf("REACTION_CHANGE_NOT_ALLOWED"),
			},
			setup: func(t *testing.T, p threadPeople) threadFixture {
				retroID := newRetro(t, p)
				item := func() string {
					_, err := retros.CreateRetroItem(retroID, p.author, "worked", "feedback")
					require.NoError(t, err)
					return insertID(t, d, `SELECT id FROM thunderdome.retro_item WHERE retro_id = $1
						ORDER BY created_date DESC LIMIT 1`, retroID)
				}
				return threadFixture{
					target: item(), other: item(),
					add: func(userID, target, html, parentID string) error {
						_, err := retros.ItemCommentAdd(retroID, target, userID, html, parentID)
						return err
					},
					edit: func(userID, commentID, html string) error {
						_, err := retros.ItemCommentEdit(retroID, userID, commentID, html)
						return err
					},
					remove: func(userID, commentID string) error {
						_, err := retros.ItemCommentDelete(retroID, userID, commentID)
						return err
					},
					react: func(userID, commentID, reaction string) error {
						_, err := retros.ItemCommentReactionAdd(retroID, commentID, userID, reaction)
						return err
					},
					unreact: func(userID, reactionID string) error {
						_, err := retros.ItemCommentReactionDelete(retroID, userID, reactionID)
						return err
					},
					moderates: func(userID string) (bool, error) { return retros.CanModerateComments(ctx, retroID, userID) },
					comments: func(target string) []threadComment {
						for _, item := range retros.GetRetroItems(retroID) {
							if item.ID == target {
								return asThread(t, item.Comments)
							}
						}
						return nil
					},
					// while brainstorm feedback is hidden, nobody else can read the author's items
					deny: func() string {
						_, err := d.DB.ExecContext(ctx, `UPDATE thunderdome.retro
							SET phase = 'brainstorm', brainstorm_visibility = 'hidden' WHERE id = $1`, retroID)
						require.NoError(t, err)
						return p.teammate
					},
				}
			},
		},
		{
			name: "retro action", facilitated: true,
			mentioned: thunderdome.NotificationTypeRetroMentioned, replied: thunderdome.NotificationTypeRetroReply,
			errs: threadErrors{
				invalid: thunderdome.ErrRetroCommentInvalid, parent: thunderdome.ErrRetroCommentParentInvalid,
				targetMissing: thunderdome.ErrRetroActionNotFound,
				notFound:      fmt.Errorf("RETRO_ACTION_COMMENT_NOT_FOUND"),
				notModerator:  fmt.Errorf("REQUIRES_COMMENT_OWNER"), reactionNotFound: fmt.Errorf("REACTION_CHANGE_NOT_ALLOWED"),
			},
			setup: func(t *testing.T, p threadPeople) threadFixture {
				retroID := newRetro(t, p)
				action := func() string {
					return insertID(t, d, `INSERT INTO thunderdome.retro_action (retro_id, content) VALUES ($1, 'act') RETURNING id`,
						retroID)
				}
				return threadFixture{
					target: action(), other: action(),
					add: func(userID, target, html, parentID string) error {
						_, err := retros.RetroActionCommentAdd(retroID, target, userID, html, parentID)
						return err
					},
					edit: func(userID, commentID, html string) error {
						_, err := retros.RetroActionCommentEdit(retroID, "", commentID, userID, html)
						return err
					},
					remove: func(userID, commentID string) error {
						_, err := retros.RetroActionCommentDelete(retroID, "", commentID, userID)
						return err
					},
					react: func(userID, commentID, reaction string) error {
						_, err := retros.RetroActionCommentReactionAdd(retroID, "", commentID, userID, reaction)
						return err
					},
					unreact: func(userID, reactionID string) error {
						_, err := retros.RetroActionCommentReactionDelete(retroID, "", "", reactionID, userID)
						return err
					},
					moderates: func(userID string) (bool, error) { return retros.CanModerateComments(ctx, retroID, userID) },
					comments: func(target string) []threadComment {
						for _, action := range retros.GetRetroActions(retroID) {
							if action.ID == target {
								return asThread(t, action.Comments)
							}
						}
						return nil
					},
				}
			},
		},
		{
			name: "storyboard story", facilitated: true,
			mentioned: thunderdome.NotificationTypeStoryboardMentioned, replied: thunderdome.NotificationTypeStoryboardReply,
			errs: threadErrors{
				invalid: thunderdome.ErrStoryboardCommentInvalid, parent: thunderdome.ErrStoryboardCommentParentInvalid,
				targetMissing: thunderdome.ErrStoryboardCommentInvalid, notFound: thunderdome.ErrStoryboardCommentNotFound,
				notModerator: fmt.Errorf("COMMENT_CHANGE_NOT_ALLOWED"), reactionNotFound: fmt.Errorf("COMMENT_CHANGE_NOT_ALLOWED"),
			},
			setup: func(t *testing.T, p threadPeople) threadFixture {
				insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
				boardID := insert(`INSERT INTO thunderdome.storyboard (owner_id, name, team_id)
					VALUES ($1, 'threads', $2) RETURNING id`, p.facilitator, p.team)
				_, err := d.DB.ExecContext(ctx,
					`INSERT INTO thunderdome.storyboard_facilitator (storyboard_id, user_id) VALUES ($1, $2)`,
					boardID, p.facilitator)
				require.NoError(t, err)
				goal := insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
					VALUES ($1, 'Goal', 'a0') RETURNING id`, boardID)
				column := insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
					VALUES ($1, $2, 'Column', 'a0') RETURNING id`, boardID, goal)
				story := func(order string) string {
					return insert(`INSERT INTO thunderdome.storyboard_story
						(storyboard_id, goal_id, column_id, name, content, display_order, author_id)
						VALUES ($1, $2, $3, 'Story', '', $4, $5) RETURNING id`, boardID, goal, column, order, p.author)
				}
				return threadFixture{
					target: story("a0"), other: story("a1"),
					add: func(userID, target, html, parentID string) error {
						_, err := storyboards.AddStoryComment(boardID, userID, target, html, parentID)
						return err
					},
					edit: func(userID, commentID, html string) error {
						_, err := storyboards.EditStoryComment(boardID, userID, commentID, html)
						return err
					},
					remove: func(userID, commentID string) error {
						_, err := storyboards.DeleteStoryComment(boardID, userID, commentID)
						return err
					},
					react: func(userID, commentID, reaction string) error {
						_, err := storyboards.StoryCommentReactionAdd(boardID, commentID, userID, reaction)
						return err
					},
					unreact: func(userID, reactionID string) error {
						_, err := storyboards.StoryCommentReactionDelete(boardID, userID, reactionID)
						return err
					},
					moderates: func(userID string) (bool, error) {
						return storyboards.CanModerateComments(ctx, boardID, userID)
					},
					comments: func(target string) []threadComment {
						for _, g := range storyboards.GetStoryboardGoals(boardID) {
							for _, c := range g.Columns {
								for _, s := range c.Stories {
									if s.ID == target {
										return asThread(t, s.Comments)
									}
								}
							}
						}
						return nil
					},
				}
			},
		},
		{
			name:      "check-in",
			mentioned: thunderdome.NotificationTypeCheckinMentioned, replied: thunderdome.NotificationTypeCheckinReply,
			errs: threadErrors{
				invalid: thunderdome.ErrCheckinCommentInvalid, parent: thunderdome.ErrCheckinCommentParentInvalid,
				targetMissing: fmt.Errorf("CHECKIN_NOT_FOUND"), notAllowed: fmt.Errorf("REQUIRES_TEAM_USER"),
				notFound:     fmt.Errorf("CHECKIN_COMMENT_NOT_FOUND"),
				notModerator: fmt.Errorf("REQUIRES_COMMENT_OWNER"), reactionNotFound: fmt.Errorf("CHECKIN_COMMENT_NOT_FOUND"),
			},
			setup: func(t *testing.T, p threadPeople) threadFixture {
				// one check-in a day for each on the team, so each fixture has a day of its own
				days++
				day := fmt.Sprintf("2027-03-%02d", days)
				checkin := func(userID string) string {
					return insertID(t, d, `INSERT INTO thunderdome.team_checkin (team_id, user_id, today, checkin_date)
						VALUES ($1, $2, 'work', $3) RETURNING id`, p.team, userID, day)
				}
				return threadFixture{
					target: checkin(p.author), other: checkin(p.teammate),
					add: func(userID, target, html, parentID string) error {
						return checkins.CheckinComment(ctx, p.team, target, userID, html, parentID)
					},
					edit: func(userID, commentID, html string) error {
						return checkins.CheckinCommentEdit(ctx, p.team, userID, commentID, html)
					},
					remove: func(userID, commentID string) error {
						return checkins.CheckinCommentDelete(ctx, p.team, userID, commentID)
					},
					react: func(userID, commentID, reaction string) error {
						return checkins.CheckinCommentReactionAdd(ctx, p.team, commentID, userID, reaction)
					},
					unreact: func(userID, reactionID string) error {
						return checkins.CheckinCommentReactionDelete(ctx, p.team, userID, reactionID)
					},
					comments: func(target string) []threadComment {
						list, err := checkins.CheckinList(ctx, p.team, day)
						require.NoError(t, err)
						for _, c := range list {
							if c.ID == target {
								return asThread(t, c.Comments)
							}
						}
						return nil
					},
					// viewers read the team, they don't write to it
					deny: func() string { return p.viewer },
				}
			},
		},
	}

	const missing = "7e1d4a30-0000-4000-8000-000000000000"

	for _, s := range surfaces {
		t.Run(s.name, func(t *testing.T) {
			p := people(t)
			// latest gives the newest comment on the target, which is the last listed
			latest := func(t *testing.T, f threadFixture, target string) threadComment {
				t.Helper()
				list := f.comments(target)
				require.NotEmpty(t, list)
				return list[len(list)-1]
			}
			listed := func(t *testing.T, userID string) []*thunderdome.Notification {
				result, err := notifications.GetUserNotifications(ctx, userID, true, true)
				require.NoError(t, err)
				return result
			}
			forget := func(t *testing.T) {
				_, err := d.DB.ExecContext(ctx, `DELETE FROM thunderdome.notification WHERE user_id = ANY($1::text[]::uuid[])`,
					[]string{p.author, p.teammate, p.facilitator, p.admin, p.viewer})
				require.NoError(t, err)
			}
			mention := func(ids ...string) string {
				html := "<p>look"
				for _, id := range ids {
					html += fmt.Sprintf(` <span data-mention="%s">@x</span>`, id)
				}
				return html + "</p>"
			}

			t.Run("a comment is sanitized, and one empty, too long or on nothing is refused", func(t *testing.T) {
				f := s.setup(t, p)

				require.NoError(t, f.add(p.author, f.target, `<p>hi</p><script>alert(1)</script>`, ""))
				got := latest(t, f, f.target)
				assert.Equal(t, "<p>hi</p>", got.Comment)
				assert.Nil(t, got.ParentID)
				assert.NotNil(t, got.Reactions)

				for name, html := range map[string]string{"empty paragraph": `<p></p>`, "only a script": `<script>x</script>`,
					"blank": "  "} {
					assert.EqualError(t, f.add(p.author, f.target, html, ""), s.errs.invalid.Error(), name)
				}
				assert.EqualError(t, f.edit(p.author, got.ID, `<p></p>`), s.errs.invalid.Error())

				// the limit counts characters, not bytes, so a comment in any script gets as much room
				longest := "<p>" + strings.Repeat("é", 20000-len("<p></p>")) + "</p>"
				require.NoError(t, f.add(p.author, f.target, longest, ""))
				assert.EqualError(t, f.add(p.author, f.target, longest+"x", ""), s.errs.invalid.Error())

				assert.EqualError(t, f.add(p.author, missing, `<p>hi</p>`, ""), s.errs.targetMissing.Error())
				assert.EqualError(t, f.add(p.author, "nope", `<p>hi</p>`, ""), s.errs.targetMissing.Error())
				assert.Len(t, f.comments(f.target), 2)
			})

			t.Run("replies go one level deep, under a comment on the same thing", func(t *testing.T) {
				f := s.setup(t, p)
				require.NoError(t, f.add(p.author, f.target, `<p>root</p>`, ""))
				root := latest(t, f, f.target).ID

				require.NoError(t, f.add(p.teammate, f.target, `<p>reply</p>`, root))
				reply := latest(t, f, f.target)
				require.NotNil(t, reply.ParentID)
				assert.Equal(t, root, *reply.ParentID)

				for name, parent := range map[string]string{
					"a reply to a reply": reply.ID, "a missing parent": missing, "a parent not a uuid": "nope",
				} {
					assert.EqualError(t, f.add(p.teammate, f.target, `<p>x</p>`, parent), s.errs.parent.Error(), name)
				}
				assert.EqualError(t, f.add(p.teammate, f.other, `<p>elsewhere</p>`, root), s.errs.parent.Error(),
					"a reply on something else")
				assert.Len(t, f.comments(f.target), 2)

				require.NoError(t, f.remove(p.author, root))
				assert.Empty(t, f.comments(f.target), "deleting a comment deletes its replies")
			})

			t.Run("reactions are added once, counted in characters, and removed only by whoever added them", func(t *testing.T) {
				f := s.setup(t, p)
				require.NoError(t, f.add(p.author, f.target, `<p>react</p>`, ""))
				commentID := latest(t, f, f.target).ID

				require.NoError(t, f.react(p.teammate, commentID, "👍"))
				require.NoError(t, f.react(p.teammate, commentID, " 👍 "), "the same reaction again is ignored")
				require.NoError(t, f.react(p.author, commentID, strings.Repeat("👍", 32)))
				reactions := latest(t, f, f.target).Reactions
				require.Len(t, reactions, 2)

				assert.EqualError(t, f.react(p.teammate, commentID, strings.Repeat("👍", 33)), s.errs.invalid.Error())
				assert.EqualError(t, f.react(p.teammate, commentID, " "), s.errs.invalid.Error())
				assert.EqualError(t, f.react(p.teammate, missing, "🎉"), s.errs.notFound.Error())

				var teammates string
				for _, r := range reactions {
					if r.UserID == p.teammate {
						teammates = r.ID
					}
				}
				assert.EqualError(t, f.unreact(p.admin, teammates), s.errs.reactionNotFound.Error(),
					"nobody moderates reactions")
				assert.EqualError(t, f.unreact(p.teammate, missing), s.errs.reactionNotFound.Error())
				require.NoError(t, f.unreact(p.teammate, teammates))
				assert.Len(t, latest(t, f, f.target).Reactions, 1)
			})

			t.Run("a comment is changed by whoever wrote it and those who moderate, nobody else", func(t *testing.T) {
				f := s.setup(t, p)
				for _, who := range []struct {
					name    string
					userID  string
					allowed bool
				}{
					{name: "author", userID: p.author, allowed: true},
					{name: "teammate", userID: p.teammate},
					{name: "facilitator", userID: p.facilitator, allowed: s.facilitated},
					{name: "team admin", userID: p.admin, allowed: true},
				} {
					require.NoError(t, f.add(p.author, f.target, `<p>original</p>`, ""))
					commentID := latest(t, f, f.target).ID

					if f.moderates != nil {
						// a page offers the controls to exactly those the server lets change others' comments
						moderates, err := f.moderates(who.userID)
						require.NoError(t, err)
						assert.Equal(t, who.allowed && who.userID != p.author, moderates, who.name)
					}

					editErr, removeErr := f.edit(who.userID, commentID, `<p>edited</p>`), f.remove(who.userID, commentID)
					if who.allowed {
						assert.NoError(t, editErr, who.name)
						assert.NoError(t, removeErr, who.name)
					} else {
						assert.EqualError(t, editErr, s.errs.notModerator.Error(), who.name)
						assert.EqualError(t, removeErr, s.errs.notModerator.Error(), who.name)
						assert.Equal(t, `<p>original</p>`, latest(t, f, f.target).Comment, who.name)
						require.NoError(t, f.remove(p.author, commentID))
					}
				}

				assert.EqualError(t, f.edit(p.author, missing, `<p>x</p>`), s.errs.notFound.Error())
				assert.EqualError(t, f.remove(p.author, missing), s.errs.notFound.Error())
				assert.EqualError(t, f.remove(p.author, "nope"), s.errs.notFound.Error())
			})

			t.Run("one who may not write there can neither comment nor react", func(t *testing.T) {
				f := s.setup(t, p)
				if f.deny == nil {
					t.Skip("anyone who reaches this surface may write to it")
				}
				require.NoError(t, f.add(p.author, f.target, `<p>root</p>`, ""))
				commentID := latest(t, f, f.target).ID

				denied := f.deny()
				assert.EqualError(t, f.add(denied, f.target, `<p>hi</p>`, ""), s.errs.notAllowed.Error())
				assert.EqualError(t, f.react(denied, commentID, "👍"), s.errs.notAllowed.Error())
				assert.Len(t, f.comments(f.target), 1)
				assert.Empty(t, latest(t, f, f.target).Reactions)
			})

			t.Run("a reply tells whose comment it answers, a mention wins, and an edit tells only the newly mentioned", func(t *testing.T) {
				f := s.setup(t, p)
				forget(t)
				require.NoError(t, f.add(p.teammate, f.target, `<p>root</p>`, ""))
				root := latest(t, f, f.target).ID
				assert.Empty(t, listed(t, p.teammate))

				require.NoError(t, f.add(p.author, f.target, `<p>answer</p>`, root))
				told := listed(t, p.teammate)
				require.Len(t, told, 1)
				assert.Equal(t, s.replied, told[0].Type)

				forget(t)
				require.NoError(t, f.add(p.author, f.target, mention(p.teammate), root))
				told = listed(t, p.teammate)
				require.Len(t, told, 1)
				assert.Equal(t, s.mentioned, told[0].Type, "a mention is told once, not also as a reply")

				forget(t)
				require.NoError(t, f.add(p.teammate, f.target, `<p>me again</p>`, root))
				assert.Empty(t, listed(t, p.teammate), "replying to oneself tells nobody")

				forget(t)
				own := latest(t, f, f.target).ID
				require.NoError(t, f.edit(p.teammate, own, mention(p.author)))
				assert.Len(t, listed(t, p.author), 1)
				forget(t)
				require.NoError(t, f.edit(p.teammate, own, mention(p.author, p.admin)+`<p>more</p>`))
				assert.Empty(t, listed(t, p.author), "already mentioned")
				told = listed(t, p.admin)
				require.Len(t, told, 1)
				assert.Equal(t, s.mentioned, told[0].Type)

				forget(t)
				assert.Error(t, f.add(p.author, missing, mention(p.admin), ""))
				assert.Empty(t, listed(t, p.admin), "a comment that is refused tells no one")
			})
		})
	}
}
