package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/competency"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/growth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSkillLinks(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	competencies := &competency.Service{DB: f.s.DB}
	plans := &growth.Service{DB: f.s.DB}
	teams := &team.Service{DB: f.s.DB}
	ann, bob, cat, dan, eve, fay := f.ids["ann"], f.ids["bob"], f.ids["cat"], f.ids["dan"], f.ids["eve"], f.ids["fay"]
	f.exec(`UPDATE thunderdome.organization_user SET role = 'ADMIN' WHERE user_id = $1`, fay)

	skill := func(org string, name string, status string) string {
		var id string
		require.NoError(t, f.s.DB.QueryRow(`INSERT INTO thunderdome.organization_skill (organization_id, name, status)
			VALUES ($1, $2, $3) RETURNING id`, org, name, status).Scan(&id))
		return id
	}
	var otherOrg string
	require.NoError(t, f.s.DB.QueryRow(
		`INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`).Scan(&otherOrg))
	golang, sql := skill(f.org, "Go", "active"), skill(f.org, "SQL", "active")
	pending, foreign := skill(f.org, "Welding", "pending"), skill(otherOrg, "Go", "active")

	save := func(id string, skills *[]thunderdome.CompetencySkillInput) error {
		return competencies.Save(ctx, fay, f.org, id,
			thunderdome.CompetencyInput{Name: "Delivery", Levels: []string{"a"}, Skills: skills})
	}
	linked := func() []string {
		library, err := competencies.Library(ctx, fay, f.org)
		require.NoError(t, err)
		require.Len(t, library.Competencies, 1)
		found := []string{}
		for _, s := range library.Competencies[0].Skills {
			found = append(found, s.Name+" "+s.Level)
		}
		return found
	}
	id := func() string {
		library, err := competencies.Library(ctx, fay, f.org)
		require.NoError(t, err)
		return library.Competencies[0].ID
	}

	t.Run("a competency lists related skills with an optional level", func(t *testing.T) {
		for _, refused := range []string{pending, foreign} {
			assert.ErrorIs(t, save("", &[]thunderdome.CompetencySkillInput{{SkillID: refused}}),
				thunderdome.ErrCompetencyInvalid)
		}
		require.NoError(t, save("", &[]thunderdome.CompetencySkillInput{
			{SkillID: golang, Level: "advanced"}, {SkillID: sql}}))
		assert.Equal(t, []string{"Go advanced", "SQL "}, linked())

		require.NoError(t, save(id(), nil))
		assert.Len(t, linked(), 2, "left out, they stay")

		f.exec(`UPDATE thunderdome.organization_skill SET status = 'retired' WHERE id = $1`, sql)
		require.NoError(t, save(id(), &[]thunderdome.CompetencySkillInput{
			{SkillID: golang, Level: "expert"}, {SkillID: sql}}), "a retired one already there stays")
		assert.Equal(t, []string{"Go expert", "SQL "}, linked())
		f.exec(`UPDATE thunderdome.organization_skill SET status = 'active' WHERE id = $1`, sql)

		member, err := competencies.Library(ctx, dan, f.org)
		require.NoError(t, err)
		assert.Len(t, member.Competencies[0].Skills, 2)
		assert.Empty(t, member.Skills, "choices are for those who define competencies")
	})

	mentor := func(userID string, skillID string, offers bool) {
		f.exec(`INSERT INTO thunderdome.organization_member_skill (organization_id, user_id, skill_id, level, mentor)
			VALUES ($1, $2, $3, 3, $4)`, f.org, userID, skillID, offers)
	}
	mentor(ann, golang, true)
	mentor(bob, golang, false)
	mentor(cat, golang, true)
	f.exec(`INSERT INTO thunderdome.organization_member_profile (organization_id, user_id, show_skills)
		VALUES ($1, $2, FALSE)`, f.org, cat)
	mentor(eve, golang, true)
	f.exec(`UPDATE thunderdome.organization_user SET disabled_date = NOW() WHERE organization_id = $1 AND user_id = $2`,
		f.org, eve)
	mentor(dan, golang, true)

	plan := func() *thunderdome.GrowthProfile {
		found, err := plans.Profile(ctx, dan, f.org, dan)
		require.NoError(t, err)
		return found
	}
	add := func(skillID string) error {
		return plans.AddAction(ctx, dan, f.org, dan,
			thunderdome.GrowthActionInput{Title: "Learn it", SkillID: skillID})
	}

	t.Run("a growth action points at a skill and shows who offers to mentor it", func(t *testing.T) {
		assert.ErrorIs(t, add(pending), thunderdome.ErrGrowthInvalid)
		assert.ErrorIs(t, add(foreign), thunderdome.ErrGrowthInvalid)
		require.NoError(t, add(golang))

		found := plan()
		assert.Len(t, found.Skills, 2)
		require.Len(t, found.Actions, 1)
		assert.Equal(t, "Go", found.Actions[0].SkillName)
		assert.Equal(t, []*thunderdome.SkillMentor{{ID: ann, Name: "ann"}}, found.Actions[0].Mentors,
			"those who offer, share and can sign in, other than the person")
	})

	t.Run("merging skills carries the links, keeping the higher level", func(t *testing.T) {
		require.NoError(t, teams.OrganizationSkillMerge(ctx, f.org, golang, sql))
		assert.Equal(t, []string{"SQL expert"}, linked())
		assert.Equal(t, "SQL", plan().Actions[0].SkillName)
	})

	t.Run("hidden and left alone with profiles off", func(t *testing.T) {
		f.exec(`UPDATE thunderdome.organization SET profiles_enabled = FALSE WHERE id = $1`, f.org)
		assert.Empty(t, linked())
		found := plan()
		assert.Empty(t, found.Skills)
		assert.Empty(t, found.Actions[0].SkillID)
		assert.Empty(t, found.Actions[0].Mentors)
		assert.ErrorIs(t, add(sql), thunderdome.ErrGrowthInvalid)
		assert.ErrorIs(t, save(id(), &[]thunderdome.CompetencySkillInput{{SkillID: sql}}),
			thunderdome.ErrCompetencyInvalid)
		require.NoError(t, save(id(), &[]thunderdome.CompetencySkillInput{}))

		f.exec(`UPDATE thunderdome.organization SET profiles_enabled = TRUE WHERE id = $1`, f.org)
		assert.Equal(t, []string{"SQL expert"}, linked())
		assert.Equal(t, "SQL", plan().Actions[0].SkillName)
	})
}
