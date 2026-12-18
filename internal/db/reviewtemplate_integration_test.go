package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/reviewtemplate"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func reviewContent(name string) thunderdome.ReviewTemplateContent {
	content := thunderdome.ReviewTemplateContent{
		Name: name, ReviewTypes: []string{"self"}, RatingScale: []string{"Low", "Mid", "High"},
		Questions: []*thunderdome.ReviewQuestion{{Heading: "Impact", AnswerType: "text", ReviewTypes: []string{"self"}}},
	}
	if err := content.Normalize(); err != nil {
		panic(err)
	}

	return content
}

func TestReviewTemplates(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	s := &reviewtemplate.Service{DB: d.DB, Logger: d.Logger}
	const org, dept, team = thunderdome.ScopeFeatureOrganization, thunderdome.ScopeFeatureDepartment, thunderdome.ScopeFeatureTeam

	author := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('Admin', 'REGISTERED') RETURNING id`)
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('Org') RETURNING id`)
	otherOrg := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('Other') RETURNING id`)
	deptID := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'Eng') RETURNING id`, orgID)
	deptTeam := insertID(t, d, `INSERT INTO thunderdome.team (name, department_id) VALUES ('Squad', $1) RETURNING id`, deptID)
	orgTeam := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('Ops', $1) RETURNING id`, orgID)
	looseTeam := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('Loose') RETURNING id`)

	create := func(kind thunderdome.ScopeFeatureKind, id string, name string) string {
		templateID, err := s.ReviewTemplateCreate(ctx, kind, id, author, reviewContent(name))
		require.NoError(t, err)

		return templateID
	}
	orgTemplate := create(org, orgID, "B org")
	create(dept, deptID, "C dept")
	teamTemplate := create(team, deptTeam, "A team")
	create(team, looseTeam, "D loose")
	create(org, otherOrg, "E other")

	listed := func(kind thunderdome.ScopeFeatureKind, id string) []string {
		templates, err := s.ReviewTemplates(ctx, kind, id)
		require.NoError(t, err)
		names := make([]string, 0, len(templates))
		for _, template := range templates {
			if template.Own {
				names = append(names, template.Name+"*")
			} else {
				names = append(names, template.Name)
			}
		}

		return names
	}
	assert.Equal(t, []string{"B org*"}, listed(org, orgID))
	assert.Equal(t, []string{"B org", "C dept*"}, listed(dept, deptID))
	assert.Equal(t, []string{"A team*", "B org", "C dept"}, listed(team, deptTeam))
	assert.Equal(t, []string{"B org"}, listed(team, orgTeam), "not another department's")
	assert.Equal(t, []string{"D loose*"}, listed(team, looseTeam))

	// only the owner changes or deletes one, so those below and elsewhere can't
	for name, scope := range map[string]struct {
		kind thunderdome.ScopeFeatureKind
		id   string
	}{"department": {dept, deptID}, "team": {team, deptTeam}, "other organization": {org, otherOrg}} {
		err := s.ReviewTemplateUpdate(ctx, scope.kind, scope.id, orgTemplate, author, reviewContent("taken"))
		assert.ErrorIs(t, err, thunderdome.ErrReviewTemplateNotFound, name)
		err = s.ReviewTemplateDelete(ctx, scope.kind, scope.id, orgTemplate)
		assert.ErrorIs(t, err, thunderdome.ErrReviewTemplateNotFound, name)
	}

	require.NoError(t, s.ReviewTemplateUpdate(ctx, org, orgID, orgTemplate, author, reviewContent("B org 2")))
	templates, err := s.ReviewTemplates(ctx, org, orgID)
	require.NoError(t, err)
	require.Len(t, templates, 1)
	assert.Equal(t, 2, templates[0].Version)
	assert.Equal(t, "B org 2", templates[0].Name)
	assert.Equal(t, org, templates[0].Scope)
	assert.Equal(t, "Impact", templates[0].Questions[0].Heading)

	var first string
	require.NoError(t, d.DB.QueryRow(`SELECT content->>'name' FROM thunderdome.review_template_version
		WHERE template_id = $1 AND version = 1`, orgTemplate).Scan(&first))
	assert.Equal(t, "B org", first, "earlier versions are kept")

	require.NoError(t, s.ReviewTemplateDelete(ctx, team, deptTeam, teamTemplate))
	assert.Equal(t, []string{"B org 2", "C dept"}, listed(team, deptTeam))
	assert.ErrorIs(t, s.ReviewTemplateUpdate(ctx, team, deptTeam, teamTemplate, author, reviewContent("back")),
		thunderdome.ErrReviewTemplateNotFound)
	var versions int
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.review_template_version
		WHERE template_id = $1`, teamTemplate).Scan(&versions))
	assert.Equal(t, 1, versions, "cycles keep their version")
}
