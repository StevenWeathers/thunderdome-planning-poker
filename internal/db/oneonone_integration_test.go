package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/objective"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/oneonone"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func oneOnOneItem(t *testing.T, kind string, content string) thunderdome.OneOnOneItemInput {
	t.Helper()
	input := thunderdome.OneOnOneItemInput{Kind: kind, Content: content}
	require.NoError(t, input.Normalize())

	return input
}

func TestOneOnOneAccess(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	s := &oneonone.Service{DB: f.s.DB}
	dan, ann, boss, eve := f.ids["dan"], f.ids["ann"], f.ids["boss"], f.ids["eve"]

	id, err := s.Create(ctx, ann, f.org, dan, "weekly", "2027-01-04")
	require.NoError(t, err)
	_, err = s.Create(ctx, dan, f.org, ann, "weekly", "2027-01-04")
	assert.ErrorIs(t, err, thunderdome.ErrOneOnOneExists)
	detail, err := s.Get(ctx, dan, id)
	require.NoError(t, err)
	require.True(t, detail.CanWrite, "linked people need not agree first")
	require.Len(t, detail.Meetings, 1)
	meeting := detail.Meetings[0].ID

	// neither an admin nor the lead's lead reads or changes it
	for _, other := range []string{boss, eve} {
		_, err := s.Get(ctx, other, id)
		assert.ErrorIs(t, err, thunderdome.ErrOneOnOneNotFound)
		assert.ErrorIs(t, s.SaveNote(ctx, other, id, meeting, "x"), thunderdome.ErrOneOnOneNotFound)
		listed, err := s.List(ctx, other)
		require.NoError(t, err)
		assert.Empty(t, listed)
	}

	// private notes are their author's alone
	require.NoError(t, s.SaveNote(ctx, ann, id, meeting, "ann only"))
	require.NoError(t, s.SaveNote(ctx, dan, id, meeting, "dan only"))
	for user, note := range map[string]string{ann: "ann only", dan: "dan only"} {
		detail, err := s.Get(ctx, user, id)
		require.NoError(t, err)
		assert.Equal(t, note, detail.Meetings[0].Note)
	}

	// unfinished actions are carried to the next meeting, finished ones and topics stay behind
	require.NoError(t, s.AddItem(ctx, ann, id, meeting, oneOnOneItem(t, "topic", "Holiday")))
	require.NoError(t, s.AddItem(ctx, ann, id, meeting, oneOnOneItem(t, "action", "Book course")))
	require.NoError(t, s.AddItem(ctx, dan, id, meeting, oneOnOneItem(t, "action", "Send notes")))
	detail, err = s.Get(ctx, ann, id)
	require.NoError(t, err)
	items := detail.Meetings[0].Items
	require.Len(t, items, 3)
	assert.ErrorIs(t, s.DeleteItem(ctx, dan, id, meeting, items[0].ID), thunderdome.ErrOneOnOneNotFound)
	require.NoError(t, s.SetItemDone(ctx, ann, id, meeting, items[2].ID, true))
	listedFor := func(user string) *thunderdome.OneOnOne {
		listed, err := s.List(ctx, user)
		require.NoError(t, err)
		require.Len(t, listed, 1)

		return listed[0]
	}
	summary := listedFor(ann)
	assert.Equal(t, []any{"", 1, 1}, []any{summary.LastDate, summary.OpenTopics, summary.OpenActions})
	require.NoError(t, s.CloseMeeting(ctx, dan, id, meeting))
	detail, err = s.Get(ctx, dan, id)
	require.NoError(t, err)
	require.Len(t, detail.Meetings, 2)
	require.Len(t, detail.Meetings[0].Items, 1)
	assert.Equal(t, "Book course", detail.Meetings[0].Items[0].Content)
	// the topic stayed behind with the meeting held
	summary = listedFor(dan)
	assert.Equal(t, []any{"2027-01-04", 0, 1}, []any{summary.LastDate, summary.OpenTopics, summary.OpenActions})
	assert.ErrorIs(t, s.AddItem(ctx, ann, id, meeting, oneOnOneItem(t, "topic", "late")),
		thunderdome.ErrOneOnOneNotFound, "a held meeting takes no more")

	// when the link ends both still read it, and neither changes it
	f.exec(`UPDATE thunderdome.organization_reporting_link SET ended_at = now() WHERE user_id = $1`, dan)
	for _, user := range []string{ann, dan} {
		detail, err := s.Get(ctx, user, id)
		require.NoError(t, err)
		assert.False(t, detail.CanWrite)
	}
	assert.ErrorIs(t, s.SetFrequency(ctx, ann, id, "monthly"), thunderdome.ErrOneOnOneReadOnly)

	// taken up again by agreement, keeping the past
	again, err := s.Create(ctx, dan, f.org, ann, "", "2027-02-01")
	require.NoError(t, err)
	assert.Equal(t, id, again)
	assert.ErrorIs(t, s.Accept(ctx, dan, id), thunderdome.ErrOneOnOneNotFound, "not by who asked")
	require.NoError(t, s.Accept(ctx, ann, id))
	require.NoError(t, s.SetFrequency(ctx, ann, id, "monthly"))

	// leaving the organization ends access, and the other keeps the past without writing
	f.exec(`DELETE FROM thunderdome.organization_user WHERE user_id = $1`, dan)
	_, err = s.Get(ctx, dan, id)
	assert.ErrorIs(t, err, thunderdome.ErrOneOnOneNotFound)
	detail, err = s.Get(ctx, ann, id)
	require.NoError(t, err)
	assert.False(t, detail.CanWrite)

	// turned off, it is not there
	f.exec(`INSERT INTO thunderdome.organization_hidden_feature (organization_id, feature) VALUES ($1, 'oneOnOnes')`,
		f.org)
	_, err = s.Get(ctx, ann, id)
	assert.ErrorIs(t, err, thunderdome.ErrOneOnOneNotFound)
}

func TestOneOnOneRequestAndTalkingPoints(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	s := &oneonone.Service{DB: f.s.DB}
	goals := &objective.Service{DB: f.s.DB}
	dan, ann, eve := f.ids["dan"], f.ids["ann"], f.ids["eve"]

	id, err := s.Create(ctx, dan, f.org, eve, "", "2027-01-04")
	require.NoError(t, err)
	detail, err := s.Get(ctx, eve, id)
	require.NoError(t, err)
	assert.True(t, detail.Requested)
	assert.False(t, detail.CanWrite)
	require.NoError(t, s.Refuse(ctx, eve, id))
	_, err = s.Get(ctx, dan, id)
	assert.ErrorIs(t, err, thunderdome.ErrOneOnOneNotFound)

	_, err = s.Create(ctx, dan, f.org, f.ids["outsider"], "", "2027-01-04")
	assert.ErrorIs(t, err, thunderdome.ErrOneOnOneUnavailable)
	_, err = s.Create(ctx, dan, f.org, f.ids["viewer"], "", "2027-01-04")
	assert.ErrorIs(t, err, thunderdome.ErrOneOnOneUnavailable)

	id, err = s.Create(ctx, ann, f.org, dan, "", "2027-01-04")
	require.NoError(t, err)
	private, err := goals.CreateGoal(ctx, dan, f.org, goalInput(t, "Dan's goal", ""), false)
	require.NoError(t, err)
	_, err = goals.CreateGoal(ctx, ann, f.org, goalInput(t, "Ann's own", ""), false)
	require.NoError(t, err)
	var fromEve string
	require.NoError(t, f.s.DB.QueryRow(`INSERT INTO thunderdome.private_feedback (author_id, recipient_id, message)
		VALUES ($1, $2, 'seen by dan alone') RETURNING id`, eve, dan).Scan(&fromEve))

	// only what both can read is offered: the lead sees the report's goal, not the other way round
	points, err := s.TalkingPoints(ctx, ann, id)
	require.NoError(t, err)
	require.Len(t, points, 1)
	assert.Equal(t, "Dan's goal", points[0].Title)

	detail, err = s.Get(ctx, ann, id)
	require.NoError(t, err)
	meeting := detail.Meetings[0].ID
	input := thunderdome.OneOnOneItemInput{Kind: "topic", RefType: "feedback", RefID: fromEve}
	require.NoError(t, input.Normalize())
	assert.ErrorIs(t, s.AddItem(ctx, dan, id, meeting, input), thunderdome.ErrOneOnOneInvalid)
	input.RefType, input.RefID = "goal", private
	require.NoError(t, s.AddItem(ctx, dan, id, meeting, input))
	detail, err = s.Get(ctx, ann, id)
	require.NoError(t, err)
	assert.Equal(t, "Dan's goal", detail.Meetings[0].Items[0].RefTitle)

	// a title is withheld once the reader can no longer open the thing
	f.exec(`INSERT INTO thunderdome.organization_hidden_feature (organization_id, feature) VALUES ($1, 'goals')`, f.org)
	detail, err = s.Get(ctx, ann, id)
	require.NoError(t, err)
	assert.Empty(t, detail.Meetings[0].Items[0].RefTitle)
}

func TestOneOnOneKeepsItsPast(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	s := &oneonone.Service{DB: f.s.DB}
	dan, ann, eve := f.ids["dan"], f.ids["ann"], f.ids["eve"]

	// declining a request to take one up again keeps a private note
	id, err := s.Create(ctx, ann, f.org, dan, "weekly", "2027-01-04")
	require.NoError(t, err)
	detail, err := s.Get(ctx, ann, id)
	require.NoError(t, err)
	meeting := detail.Meetings[0].ID
	require.NoError(t, s.SaveNote(ctx, ann, id, meeting, "keep me\x00"))
	require.NoError(t, s.AddItem(ctx, ann, id, meeting, oneOnOneItem(t, "action", "Carry me")))
	require.NoError(t, s.CloseMeeting(ctx, ann, id, meeting))
	f.exec(`UPDATE thunderdome.organization_reporting_link SET ended_at = clock_timestamp() WHERE user_id = $1`, dan)
	_, err = s.Create(ctx, dan, f.org, ann, "", "2027-03-01")
	require.NoError(t, err)
	require.NoError(t, s.Refuse(ctx, ann, id))
	detail, err = s.Get(ctx, ann, id)
	require.NoError(t, err)
	assert.False(t, detail.CanWrite)
	assert.Equal(t, "keep me", detail.Meetings[len(detail.Meetings)-1].Note)
	require.Len(t, detail.Meetings[0].Items, 1, "the unfinished action came along")

	// what two agreed to ends when a reporting link between them does
	agreed, err := s.Create(ctx, dan, f.org, eve, "", "2027-01-04")
	require.NoError(t, err)
	require.NoError(t, s.Accept(ctx, eve, agreed))
	f.exec(`INSERT INTO thunderdome.organization_reporting_link
			(organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary, ended_at)
		SELECT organization_id, $1, $2, role_id, role_name, role_kind, is_primary, clock_timestamp()
		FROM thunderdome.organization_reporting_link LIMIT 1`, eve, dan)
	detail, err = s.Get(ctx, eve, agreed)
	require.NoError(t, err)
	assert.False(t, detail.CanWrite)
}
