package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestParkingLotWorkItem checks that an item is only linked to a work item the person can open, and that the link
// is kept by a change that doesn't name one.
func TestParkingLotWorkItem(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &team.CheckinService{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	member, colleague := insertUser(t, d), insertUser(t, d)
	for _, id := range []string{member, colleague} {
		_, err := d.DB.Exec(`UPDATE thunderdome.users SET email = id||'@example.dev' WHERE id = $1`, id)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)
		require.NoError(t, err)
	}
	// the member can also open a project of the organization, which the colleague can't
	_, err := d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.org, member)
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.orgProject, member)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(projectID string) string {
		item, err := items.CreateItem(ctx, projectID, member,
			thunderdome.ItemInput{Title: "work", TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)

		return item.ID
	}
	open, hidden := newItem(f.teamProject), newItem(f.orgProject)
	link := func(id string) *string { return &id }

	t.Run("an item links to a work item the person can open", func(t *testing.T) {
		item, err := svc.ParkingLotCreate(ctx, f.team, colleague,
			thunderdome.ParkingLotItemInput{Title: "linked", WorkItemID: link(open)})

		require.NoError(t, err)
		assert.Equal(t, open, *item.WorkItemID)
	})

	t.Run("one they can't open is refused", func(t *testing.T) {
		_, err := svc.ParkingLotCreate(ctx, f.team, colleague,
			thunderdome.ParkingLotItemInput{Title: "linked", WorkItemID: link(hidden)})

		assert.ErrorIs(t, err, thunderdome.ErrParkingLotItemInvalid)
	})

	t.Run("a change keeps the link unless it names another or none, and keeps one the person can't open", func(t *testing.T) {
		item, err := svc.ParkingLotCreate(ctx, f.team, member,
			thunderdome.ParkingLotItemInput{Title: "linked", OwnerID: colleague, WorkItemID: link(hidden)})
		require.NoError(t, err)

		kept, err := svc.ParkingLotUpdate(ctx, f.team, member, item.ID,
			thunderdome.ParkingLotItemInput{Title: "left out", OwnerID: colleague})
		require.NoError(t, err)
		assert.Equal(t, hidden, *kept.WorkItemID)

		// the colleague, who can't open it, changes the item and sends back the link they were given
		kept, err = svc.ParkingLotUpdate(ctx, f.team, colleague, item.ID,
			thunderdome.ParkingLotItemInput{Title: "same", OwnerID: colleague, WorkItemID: link(hidden)})
		require.NoError(t, err)
		assert.Equal(t, hidden, *kept.WorkItemID)

		_, err = svc.ParkingLotUpdate(ctx, f.team, member, item.ID,
			thunderdome.ParkingLotItemInput{Title: "other", WorkItemID: link(open)})
		require.NoError(t, err)

		cleared, err := svc.ParkingLotUpdate(ctx, f.team, member, item.ID,
			thunderdome.ParkingLotItemInput{Title: "none", WorkItemID: link("")})
		require.NoError(t, err)
		assert.Nil(t, cleared.WorkItemID)
	})

	t.Run("the link goes when the work item does", func(t *testing.T) {
		item, err := svc.ParkingLotCreate(ctx, f.team, member,
			thunderdome.ParkingLotItemInput{Title: "linked", WorkItemID: link(open)})
		require.NoError(t, err)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.project_item WHERE id = $1`, open)
		require.NoError(t, err)

		got, err := svc.ParkingLotGet(ctx, f.team, item.ID)

		require.NoError(t, err)
		assert.Nil(t, got.WorkItemID)
	})
}
