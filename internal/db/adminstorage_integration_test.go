package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type storageFixture struct {
	t *testing.T
	d *db.Service
}

func (f storageFixture) exec(query string, args ...any) {
	f.t.Helper()
	_, err := f.d.DB.Exec(query, args...)
	require.NoError(f.t, err)
}

func (f storageFixture) id(query string, args ...any) string {
	f.t.Helper()
	return insertID(f.t, f.d, query, args...)
}

func (f storageFixture) user(name string) string {
	return f.id(`INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
}

// project makes a project owned by the column, which is organization_id, department_id or team_id
func (f storageFixture) project(column string, ownerID string, name string) string {
	return f.id(`INSERT INTO thunderdome.project (name, project_key, `+column+`) VALUES ($1::varchar, upper($1), $2)
		RETURNING id`, name, ownerID)
}

func (f storageFixture) wiki(column string, ownerID string) string {
	return f.id(`INSERT INTO thunderdome.wiki (`+column+`) VALUES ($1) RETURNING id`, ownerID)
}

func (f storageFixture) projectImage(projectID string, size int) {
	f.exec(`INSERT INTO thunderdome.project_image (project_id, content_type, size, storage, storage_key)
		VALUES ($1, 'image/png', $2, 's3', gen_random_uuid()::text)`, projectID, size)
}

func (f storageFixture) wikiFile(wikiID string, kind string, size int) {
	f.exec(`INSERT INTO thunderdome.wiki_file (wiki_id, kind, content_type, size, storage, storage_key)
		VALUES ($1, $2, 'image/png', $3, 's3', gen_random_uuid()::text)`, wikiID, kind, size)
}

func (f storageFixture) itemAttachment(projectID string, size int) {
	statusID := f.id(`SELECT id FROM thunderdome.item_status LIMIT 1`)
	typeID := f.id(`SELECT id FROM thunderdome.item_type WHERE organization_id IS NULL LIMIT 1`)
	userID := f.user("author")
	itemID := f.id(`INSERT INTO thunderdome.project_item
		(project_id, item_key, rank, status_id, title, type_id, created_by)
		VALUES ($1, 'K-' || left(gen_random_uuid()::text, 8), gen_random_uuid()::text, $2, 'item', $3, $4) RETURNING id`,
		projectID, statusID, typeID, userID)
	f.exec(`INSERT INTO thunderdome.project_item_attachment
		(project_id, item_id, name, content_type, size, storage, storage_key)
		VALUES ($1, $2, 'secret.txt', 'text/plain', $3, 's3', gen_random_uuid()::text)`, projectID, itemID, size)
}

func (f storageFixture) logo(column string, ownerID string, size int) {
	f.exec(`INSERT INTO thunderdome.entity_logo (`+column+`, content_type, size, storage, storage_key)
		VALUES ($1, 'image/png', $2, 's3', gen_random_uuid()::text)`, ownerID, size)
}

func (f storageFixture) avatar(userID string, size int) {
	f.exec(`INSERT INTO thunderdome.user_avatar (user_id, content_type, size, storage, storage_key)
		VALUES ($1, 'image/png', $2, 's3', gen_random_uuid()::text)`, userID, size)
}

// pokerImage adds a game of the team, or of the user alone when teamID is empty, with an image
func (f storageFixture) pokerImage(teamID string, userID string, size int) string {
	pokerID := f.id(`INSERT INTO thunderdome.poker (name, owner_id, team_id)
		VALUES ('g', $1, NULLIF($2, '')::uuid) RETURNING id`, userID, teamID)
	storyID := f.id(`INSERT INTO thunderdome.poker_story (poker_id, name, position) VALUES ($1, 's', 0) RETURNING id`,
		pokerID)
	f.exec(`INSERT INTO thunderdome.poker_imported_image
		(poker_id, story_id, source_url, content_type, size, storage, storage_key)
		VALUES ($1, $2, 'u', 'image/png', $3, 's3', gen_random_uuid()::text)`, pokerID, storyID, size)

	return pokerID
}

func (f storageFixture) storyAttachment(teamID string, userID string, size int) string {
	boardID := f.id(`INSERT INTO thunderdome.storyboard (name, owner_id, team_id)
		VALUES ('b', $1, NULLIF($2, '')::uuid) RETURNING id`, userID, teamID)
	goalID := f.id(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
		VALUES ($1, 'g', 'a') RETURNING id`, boardID)
	columnID := f.id(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
		VALUES ($1, $2, 'c', 'a') RETURNING id`, boardID, goalID)
	storyID := f.id(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name, display_order)
		VALUES ($1, $2, $3, 's', 'a') RETURNING id`, boardID, goalID, columnID)
	f.exec(`INSERT INTO thunderdome.storyboard_story_attachment
		(storyboard_id, story_id, name, content_type, size, storage, storage_key)
		VALUES ($1, $2, 'secret.txt', 'text/plain', $3, 's3', gen_random_uuid()::text)`, boardID, storyID, size)

	return boardID
}

func ownerBytes(owners []*thunderdome.StorageOwner) map[string]map[string]int64 {
	found := make(map[string]map[string]int64, len(owners))
	for _, o := range owners {
		used := map[string]int64{}
		for kind, n := range o.ByKind {
			if n > 0 {
				used[kind] = n
			}
		}
		found[o.Name] = used
	}

	return found
}

func TestAdminStorageAttribution(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	f := storageFixture{t: t, d: d}
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}

	empty, err := svc.StorageTotals(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(0), empty.TotalBytes)
	assert.Len(t, empty.ByKind, len(thunderdome.StorageKinds))
	none, count, err := svc.StorageOwners(ctx, thunderdome.StorageOwnerOrganization, thunderdome.StorageSortTotal,
		true, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
	assert.NotNil(t, none)

	orgID := f.id(`INSERT INTO thunderdome.organization (name) VALUES ('org') RETURNING id`)
	deptID := f.id(`INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'dept') RETURNING id`, orgID)
	orgTeamID := f.id(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('org team', $1) RETURNING id`, orgID)
	deptTeamID := f.id(`INSERT INTO thunderdome.team (name, department_id) VALUES ('dept team', $1) RETURNING id`, deptID)
	teamID := f.id(`INSERT INTO thunderdome.team (name) VALUES ('loners') RETURNING id`)
	userID := f.user("solo")

	orgProject := f.project("organization_id", orgID, "orgp")
	deptProject := f.project("department_id", deptID, "deptp")
	deptTeamProject := f.project("team_id", deptTeamID, "dtp")
	teamProject := f.project("team_id", teamID, "tp")

	// every way a file can belong to the organization, each a power of two so a missed one shows
	f.projectImage(orgProject, 1)
	f.projectImage(deptProject, 2)
	f.projectImage(deptTeamProject, 4)
	f.wikiFile(f.wiki("organization_id", orgID), "image", 8)
	f.wikiFile(f.wiki("department_id", deptID), "image", 16)
	f.wikiFile(f.wiki("team_id", orgTeamID), "image", 32)
	f.wikiFile(f.wiki("project_id", orgProject), "file", 64)
	f.itemAttachment(deptTeamProject, 128)
	f.storyAttachment(orgTeamID, userID, 256)
	f.pokerImage(deptTeamID, userID, 512)
	f.logo("organization_id", orgID, 1024)
	f.logo("department_id", deptID, 2048)
	f.logo("team_id", deptTeamID, 4096)
	f.logo("project_id", deptProject, 8192)

	// a game and storyboard with no team belong to the owner of the project they are linked to, counted once however
	// many they are linked to
	game := f.pokerImage("", userID, 16384)
	board := f.storyAttachment("", userID, 32768)
	for _, projectID := range []string{orgProject, deptProject} {
		f.exec(`INSERT INTO thunderdome.project_poker (project_id, poker_id) VALUES ($1, $2)`, projectID, game)
		f.exec(`INSERT INTO thunderdome.project_storyboard (project_id, storyboard_id) VALUES ($1, $2)`, projectID, board)
	}

	// a team outside any organization
	f.projectImage(teamProject, 3)
	f.wikiFile(f.wiki("team_id", teamID), "file", 5)
	f.pokerImage(teamID, userID, 7)
	f.storyAttachment(teamID, userID, 11)
	f.logo("team_id", teamID, 13)

	// a user's own
	f.avatar(userID, 17)
	f.pokerImage("", userID, 19)
	f.storyAttachment("", userID, 23)

	orgs, count, err := svc.StorageOwners(ctx, thunderdome.StorageOwnerOrganization, thunderdome.StorageSortTotal,
		true, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	require.Len(t, orgs, 1)
	assert.Equal(t, orgID, orgs[0].ID)
	assert.Equal(t, int64(65535), orgs[0].TotalBytes)
	assert.Equal(t, map[string]map[string]int64{"org": {
		"project_image": 7, "wiki_image": 56, "wiki_file": 64, "item_attachment": 128, "story_attachment": 33024,
		"poker_image": 16896, "entity_logo": 15360,
	}}, ownerBytes(orgs))

	teams, count, err := svc.StorageOwners(ctx, thunderdome.StorageOwnerTeam, thunderdome.StorageSortTotal, true, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Equal(t, map[string]map[string]int64{"loners": {
		"project_image": 3, "wiki_file": 5, "poker_image": 7, "story_attachment": 11, "entity_logo": 13,
	}}, ownerBytes(teams))

	users, count, err := svc.StorageOwners(ctx, thunderdome.StorageOwnerUser, thunderdome.StorageSortTotal, true, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Equal(t, map[string]map[string]int64{"solo": {
		"user_avatar": 17, "poker_image": 19, "story_attachment": 23,
	}}, ownerBytes(users))

	totals, err := svc.StorageTotals(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(65535+39+59), totals.TotalBytes)
	assert.Equal(t, int64(10), totals.ByKind["project_image"])
	assert.Equal(t, int64(17), totals.ByKind["user_avatar"])
}

func TestAdminStorageOwnersSortAndPage(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	f := storageFixture{t: t, d: d}
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}

	avatar := f.user("bravo")
	f.avatar(avatar, 100)
	f.pokerImage("", f.user("alpha"), 10)
	f.pokerImage("", f.user("charlie"), 50)

	names := func(sort string, desc bool, limit int, offset int) []string {
		t.Helper()
		owners, count, err := svc.StorageOwners(ctx, thunderdome.StorageOwnerUser, sort, desc, limit, offset)
		require.NoError(t, err)
		assert.Equal(t, 3, count)
		found := make([]string, 0, len(owners))
		for _, o := range owners {
			found = append(found, o.Name)
		}
		return found
	}

	assert.Equal(t, []string{"bravo", "charlie", "alpha"}, names(thunderdome.StorageSortTotal, true, 10, 0))
	assert.Equal(t, []string{"alpha", "bravo", "charlie"}, names(thunderdome.StorageSortName, false, 10, 0))
	assert.Equal(t, []string{"charlie", "alpha", "bravo"}, names(thunderdome.StoragePokerImage, true, 10, 0))
	assert.Equal(t, []string{"charlie"}, names(thunderdome.StorageSortTotal, true, 1, 1))

	// a page past the end still says how many there are
	assert.Empty(t, names(thunderdome.StorageSortTotal, true, 10, 10))

	_, _, err := svc.StorageOwners(ctx, "nobody", thunderdome.StorageSortTotal, true, 10, 0)
	assert.Error(t, err)
	_, _, err = svc.StorageOwners(ctx, thunderdome.StorageOwnerUser, "name; DROP TABLE x", true, 10, 0)
	assert.Error(t, err)
}

func TestAdminStorageLimits(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	f := storageFixture{t: t, d: d}
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}

	orgID := f.id(`INSERT INTO thunderdome.organization (name) VALUES ('org') RETURNING id`)
	deptID := f.id(`INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'dept') RETURNING id`, orgID)
	teamID := f.id(`INSERT INTO thunderdome.team (name) VALUES ('team') RETURNING id`)
	projectID := f.project("team_id", teamID, "proj")

	// a project's images are those of its work items and its wiki, its attachments those of its items and wiki files
	projectWiki := f.wiki("project_id", projectID)
	f.projectImage(projectID, 50)
	f.wikiFile(projectWiki, "image", 30)
	f.itemAttachment(projectID, 100)
	f.wikiFile(projectWiki, "file", 100)
	f.wikiFile(f.wiki("department_id", deptID), "image", 90)
	// wiki files of another owner aren't part of the limits reported
	f.wikiFile(f.wiki("team_id", teamID), "file", 999)

	limits := thunderdome.StorageLimits{ImagesBytes: 200, ImagesFreeBytes: 100, AttachmentsBytes: 250}
	use := func() map[string]thunderdome.StorageLimitUse {
		t.Helper()
		found, count, _, err := svc.StorageLimitUse(ctx, limits, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, len(found), count)
		byName := map[string]thunderdome.StorageLimitUse{}
		for _, u := range found {
			byName[u.Name+" "+u.Measure] = *u
		}
		return byName
	}

	got := use()
	require.Len(t, got, 3)
	assert.Equal(t, thunderdome.StorageLimitUse{
		Type: "project", ID: projectID, Name: "proj", Measure: "images", UsedBytes: 80, LimitBytes: 200, Percent: 40,
	}, got["proj images"])
	assert.Equal(t, thunderdome.StorageLimitUse{
		Type: "project", ID: projectID, Name: "proj", Measure: "attachments", UsedBytes: 200, LimitBytes: 250,
		Percent: 80, NearLimit: true,
	}, got["proj attachments"])
	assert.Equal(t, orgID, got["dept images"].OrganizationID)
	assert.Equal(t, int64(200), got["dept images"].LimitBytes)

	// with subscriptions on, those without one have the free limit
	limits.SubscriptionsEnabled = true
	got = use()
	assert.Equal(t, int64(100), got["proj images"].LimitBytes)
	assert.True(t, got["proj images"].NearLimit)
	assert.Equal(t, 90, got["dept images"].Percent)
	// a project near two of its limits is one near a limit
	_, _, both, err := svc.StorageLimitUse(ctx, limits, 1, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, both)

	// an organization's subscription covers its department's wiki, a team's covers its projects
	subscriber := f.user("payer")
	f.exec(`INSERT INTO thunderdome.subscription
		(user_id, organization_id, customer_id, subscription_id, type, active, expires)
		VALUES ($1, $2, 'c', 's1', 'organization', TRUE, NOW() + INTERVAL '1 day')`, subscriber, orgID)
	f.exec(`INSERT INTO thunderdome.subscription
		(user_id, team_id, customer_id, subscription_id, type, active, expires)
		VALUES ($1, $2, 'c2', 's2', 'team', TRUE, NOW() + INTERVAL '1 day')`, subscriber, teamID)
	got = use()
	assert.Equal(t, int64(200), got["proj images"].LimitBytes)
	assert.Equal(t, int64(200), got["dept images"].LimitBytes)

	// the fullest come first
	first, count, near, err := svc.StorageLimitUse(ctx, limits, 1, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, near)
	assert.Equal(t, 3, count)
	require.Len(t, first, 1)
	assert.Equal(t, "proj", first[0].Name)
	assert.Equal(t, "attachments", first[0].Measure)
}
