package db_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiMentions(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	user := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, type, email, verified) VALUES ($1, 'REGISTERED', $2, true)
			RETURNING id`, name, name+"@example.com")
	}
	author, member, viewer, outsider := user("author"), user("member"), user("viewer"), user("outsider")
	orgAdmin, orgMember, deptMember := user("orgadmin"), user("orgmember"), user("deptmember")
	guest := insertUser(t, d)
	everyone := []string{author, member, viewer, outsider, orgAdmin, orgMember, deptMember, guest}

	orgID := insert(`INSERT INTO thunderdome.organization (name) VALUES ('o') RETURNING id`)
	departmentID := insert(`INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'd') RETURNING id`, orgID)
	teamID := insert(`INSERT INTO thunderdome.team (name, department_id) VALUES ('t', $1) RETURNING id`, departmentID)
	projectID := insert(`INSERT INTO thunderdome.project (project_key, name, team_id)
		VALUES ('MENT', 'p', $1) RETURNING id`, teamID)
	exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
		VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER')`, orgID, orgAdmin, orgMember)
	exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		departmentID, deptMember)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role)
		VALUES ($1, $2, 'MEMBER'), ($1, $3, 'MEMBER'), ($1, $4, 'MEMBER')`, teamID, author, member, guest)
	// someone invited to the project alone, who reads it and nothing else
	exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'VIEWER')`, projectID, viewer)

	mentions := func(ids ...string) string {
		var body strings.Builder
		for _, id := range ids {
			fmt.Fprintf(&body, `<p><span data-mention="%s">@someone</span></p>`, id)
		}
		return body.String()
	}
	listed := func(userID string) []*thunderdome.Notification {
		result, err := notifications.GetUserNotifications(ctx, userID, true, true)
		require.NoError(t, err)
		return result
	}
	told := func() []string {
		ids := make([]string, 0)
		for _, id := range everyone {
			if len(listed(id)) > 0 {
				ids = append(ids, id)
			}
		}
		return ids
	}
	forget := func() {
		exec(`DELETE FROM thunderdome.notification`)
	}

	cases := []struct {
		name     string
		scope    thunderdome.WikiScope
		readers  []string
		pathData map[string]string
	}{
		{"project", thunderdome.WikiScope{ProjectID: projectID}, []string{author, member, viewer, orgAdmin},
			map[string]string{"projectId": projectID}},
		{"team", thunderdome.WikiScope{TeamID: teamID}, []string{author, member, orgAdmin},
			map[string]string{"teamId": teamID, "departmentId": departmentID, "organizationId": orgID}},
		{"department", thunderdome.WikiScope{DepartmentID: departmentID}, []string{deptMember, orgAdmin},
			map[string]string{"departmentId": departmentID, "organizationId": orgID}},
		{"organization", thunderdome.WikiScope{OrganizationID: orgID}, []string{orgAdmin, orgMember},
			map[string]string{"organizationId": orgID}},
	}
	for _, tc := range cases {
		t.Run(tc.name+" mentions reach those who can read, and no one else", func(t *testing.T) {
			forget()
			people, err := svc.Mentionable(ctx, tc.scope)
			require.NoError(t, err)
			offered := make([]string, 0, len(people))
			for _, person := range people {
				offered = append(offered, person.ID)
			}
			assert.ElementsMatch(t, tc.readers, offered)

			wikiID, err := svc.EnsureWiki(ctx, tc.scope)
			require.NoError(t, err)
			// someone who isn't the author, who is never told of their own
			actor := tc.readers[0]
			pageID, err := svc.CreatePage(ctx, wikiID, actor, nil,
				thunderdome.WikiPageInput{Title: "Plans", BodyHTML: mentions(everyone...)})
			require.NoError(t, err)

			assert.ElementsMatch(t, tc.readers[1:], told())
			notice := listed(tc.readers[1])[0]
			assert.Equal(t, thunderdome.NotificationTypeWikiMentioned, notice.Type)
			assert.Equal(t, pageID, *notice.ReferenceID)
			assert.Equal(t, "Plans", notice.Data["name"])
			for key, value := range tc.pathData {
				assert.Equal(t, value, notice.Data[key], key)
			}
		})
	}

	t.Run("only a new mention notifies, and a page in the trash is not listed or emailed", func(t *testing.T) {
		wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: teamID})
		require.NoError(t, err)
		pageID, err := svc.CreatePage(ctx, wikiID, author, nil,
			thunderdome.WikiPageInput{Title: "Notes", BodyHTML: mentions(member)})
		require.NoError(t, err)
		forget()
		// being mentioned starts watching, whose notices are tested elsewhere
		exec(`DELETE FROM thunderdome.wiki_page_watcher`)

		require.NoError(t, svc.UpdatePage(ctx, wikiID, pageID, author, 1,
			thunderdome.WikiPageInput{Title: "Notes", BodyHTML: mentions(member) + "<p>more</p>"}))
		assert.Empty(t, told())

		require.NoError(t, svc.UpdatePage(ctx, wikiID, pageID, author, 2, thunderdome.WikiPageInput{
			Title: "Notes", Format: thunderdome.WikiFormatMarkdown,
			Markdown: "[@M](mention:" + member + ") and [@A](mention:" + orgAdmin + ")",
		}))
		assert.Equal(t, []string{orgAdmin}, told())

		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 500)
		require.NoError(t, err)
		require.Len(t, queued, 1)
		assert.Equal(t, pageID, queued[0].PageID)
		assert.Equal(t, "Notes", queued[0].PageTitle)
		assert.Equal(t, teamID, queued[0].OwnerTeamID)
		assert.Equal(t, orgID, queued[0].OwnerOrgID)

		// those mentioned started watching the page, who are told of its deletion, which isn't what is tested here
		exec(`DELETE FROM thunderdome.wiki_page_watcher`)
		require.NoError(t, svc.DeletePage(ctx, wikiID, pageID, author, true))
		assert.Empty(t, told())
		exec(`UPDATE thunderdome.notification SET email_last_attempt_date = NULL`)
		queued, err = notifications.ItemEmailClaim(ctx, 5, time.Minute, 500)
		require.NoError(t, err)
		assert.Empty(t, queued)
	})

	t.Run("project wiki notices are left out where projects are off", func(t *testing.T) {
		forget()
		wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: projectID})
		require.NoError(t, err)
		_, err = svc.CreatePage(ctx, wikiID, author, nil,
			thunderdome.WikiPageInput{Title: "Goals", BodyHTML: mentions(member)})
		require.NoError(t, err)

		result, err := notifications.GetUserNotifications(ctx, member, true, false)
		require.NoError(t, err)
		assert.Empty(t, result)
		assert.Len(t, listed(member), 1)
	})
}
