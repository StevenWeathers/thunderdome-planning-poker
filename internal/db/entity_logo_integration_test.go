package db_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/entitylogo"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestEntityLogos(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	userID := insertUser(t, d)
	logos := &entitylogo.Service{DB: d.DB, Logger: d.Logger}
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	projects := &project.Service{DB: d.DB, Logger: d.Logger}

	org, err := orgs.OrganizationCreate(ctx, userID, "Acme", "")
	require.NoError(t, err)
	dept, err := orgs.DepartmentCreate(ctx, org.ID, "Platform", "")
	require.NoError(t, err)
	owningTeam, err := teams.TeamCreate(ctx, userID, "Core", "")
	require.NoError(t, err)
	work := &thunderdome.Project{ProjectKey: "APP", Name: "App", TeamID: &owningTeam.ID}
	require.NoError(t, projects.CreateProject(ctx, work))

	owners := []struct {
		kind thunderdome.EntityLogoKind
		id   string
		// the version the owner's own read shows
		version func() int64
	}{
		{thunderdome.EntityLogoTeam, owningTeam.ID, func() int64 {
			got, err := teams.TeamGetByID(ctx, owningTeam.ID)
			require.NoError(t, err)
			return got.LogoVersion
		}},
		{thunderdome.EntityLogoOrganization, org.ID, func() int64 {
			got, err := orgs.OrganizationGetByID(ctx, org.ID)
			require.NoError(t, err)
			return got.LogoVersion
		}},
		{thunderdome.EntityLogoDepartment, dept.ID, func() int64 {
			got, err := orgs.DepartmentGetByID(ctx, dept.ID)
			require.NoError(t, err)
			return got.LogoVersion
		}},
		{thunderdome.EntityLogoProject, work.ID, func() int64 {
			got, err := projects.GetProjectByID(ctx, work.ID)
			require.NoError(t, err)
			return got.LogoVersion
		}},
	}

	for _, owner := range owners {
		t.Run(string(owner.kind), func(t *testing.T) {
			_, err := logos.GetLogo(ctx, owner.kind, owner.id)
			assert.ErrorIs(t, err, thunderdome.ErrLogoNotFound)
			assert.Zero(t, owner.version(), "nothing uploaded yet")

			first, err := logos.SetLogo(ctx, owner.kind, owner.id, thunderdome.EntityLogo{ContentType: "image/png", Data: []byte("one")})
			require.NoError(t, err)
			assert.NotZero(t, first)
			assert.Equal(t, first, owner.version())
			got, err := logos.GetLogo(ctx, owner.kind, owner.id)
			require.NoError(t, err)
			assert.Equal(t, "image/png", got.ContentType)
			assert.Equal(t, []byte("one"), got.Data)

			// a new logo replaces it, under a new version
			second, err := logos.SetLogo(ctx, owner.kind, owner.id, thunderdome.EntityLogo{ContentType: "image/png", Data: []byte("two")})
			require.NoError(t, err)
			assert.GreaterOrEqual(t, second, first)
			got, err = logos.GetLogo(ctx, owner.kind, owner.id)
			require.NoError(t, err)
			assert.Equal(t, []byte("two"), got.Data)
			var count int
			require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.entity_logo`).Scan(&count))
			assert.Equal(t, 1, count, "one logo for each owner")

			require.NoError(t, logos.DeleteLogo(ctx, owner.kind, owner.id))
			_, err = logos.GetLogo(ctx, owner.kind, owner.id)
			assert.ErrorIs(t, err, thunderdome.ErrLogoNotFound)
			assert.Zero(t, owner.version())
			// removing what isn't there is no error
			require.NoError(t, logos.DeleteLogo(ctx, owner.kind, owner.id))
		})
	}

	t.Run("owners are told apart", func(t *testing.T) {
		_, err := logos.SetLogo(ctx, thunderdome.EntityLogoTeam, owningTeam.ID, thunderdome.EntityLogo{ContentType: "image/png", Data: []byte("team")})
		require.NoError(t, err)

		_, err = logos.GetLogo(ctx, thunderdome.EntityLogoOrganization, org.ID)
		assert.ErrorIs(t, err, thunderdome.ErrLogoNotFound)
		_, err = logos.GetLogo(ctx, thunderdome.EntityLogoProject, work.ID)
		assert.ErrorIs(t, err, thunderdome.ErrLogoNotFound)
	})

	t.Run("lists and project contexts show the version", func(t *testing.T) {
		got, err := teams.TeamGetByID(ctx, owningTeam.ID)
		require.NoError(t, err)
		require.NotZero(t, got.LogoVersion)

		versions := map[string]int64{}
		for _, listed := range teams.TeamListByUser(ctx, userID, 20, 0) {
			versions[listed.ID] = listed.LogoVersion
		}
		assert.Equal(t, got.LogoVersion, versions[owningTeam.ID])

		projectContext, err := projects.GetProjectContext(ctx, work.ID, userID)
		require.NoError(t, err)
		assert.Equal(t, got.LogoVersion, projectContext.Team.LogoVersion)
	})

	t.Run("a logo goes with its owner", func(t *testing.T) {
		require.NoError(t, teams.TeamDelete(ctx, owningTeam.ID))

		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.entity_logo`).Scan(&count))
		assert.Zero(t, count)
	})

	t.Run("an owner that is gone", func(t *testing.T) {
		_, err := logos.SetLogo(ctx, thunderdome.EntityLogoTeam, owningTeam.ID, thunderdome.EntityLogo{ContentType: "image/png", Data: []byte("x")})
		assert.ErrorIs(t, err, thunderdome.ErrLogoNotFound)
	})
}

func TestEntityLogosKeptOutsideTheDatabase(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	inDatabase := &entitylogo.Service{DB: d.DB, Logger: d.Logger}
	inFiles := &entitylogo.Service{DB: d.DB, Logger: d.Logger, Storage: store}
	backend := store.ActiveBackend()
	logo := func(data string) thunderdome.EntityLogo {
		return thunderdome.EntityLogo{ContentType: "image/png", Data: []byte(data)}
	}
	where := func(ownerID string) (place string, key string, hasData bool) {
		var k sql.NullString
		var data []byte
		require.NoError(t, d.DB.QueryRow(
			`SELECT storage, storage_key, data FROM thunderdome.entity_logo WHERE team_id = $1`, ownerID,
		).Scan(&place, &k, &data))

		return place, k.String, data != nil
	}
	exists := func(key string) bool {
		_, err := backend.Get(ctx, key, 1<<20)
		return err == nil
	}
	age := func(key string) {
		old := time.Now().Add(-3 * time.Hour)
		require.NoError(t, os.Chtimes(filepath.Join(dir, filepath.FromSlash(key)), old, old))
	}

	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('files') RETURNING id`)
	_, err := inFiles.SetLogo(ctx, thunderdome.EntityLogoTeam, teamID, logo("first"))
	require.NoError(t, err)

	t.Run("the bytes are kept in files, outside the row", func(t *testing.T) {
		place, key, hasData := where(teamID)
		assert.Equal(t, "filesystem", place)
		assert.NotEmpty(t, key)
		assert.False(t, hasData)
		assert.True(t, exists(key))

		got, err := inFiles.GetLogo(ctx, thunderdome.EntityLogoTeam, teamID)
		require.NoError(t, err)
		assert.Equal(t, "first", string(got.Data))
	})

	t.Run("a replaced logo's file is removed", func(t *testing.T) {
		_, first, _ := where(teamID)

		_, err := inFiles.SetLogo(ctx, thunderdome.EntityLogoTeam, teamID, logo("second"))
		require.NoError(t, err)

		_, second, _ := where(teamID)
		assert.NotEqual(t, first, second)
		assert.False(t, exists(first))
		assert.True(t, exists(second))
	})

	t.Run("a removed logo's file is removed", func(t *testing.T) {
		_, key, _ := where(teamID)

		require.NoError(t, inFiles.DeleteLogo(ctx, thunderdome.EntityLogoTeam, teamID))

		assert.False(t, exists(key))
	})

	t.Run("migrate-images moves a logo kept in the database", func(t *testing.T) {
		_, err := inDatabase.SetLogo(ctx, thunderdome.EntityLogoTeam, teamID, logo("in the row"))
		require.NoError(t, err)
		place, _, hasData := where(teamID)
		require.Equal(t, "database", place)
		require.True(t, hasData)

		mover := &storage.Mover{DB: d.DB, Store: store, Logger: d.Logger}
		report, err := mover.Move(ctx, storage.MoveOptions{To: storage.Filesystem})

		require.NoError(t, err)
		assert.Equal(t, 1, report.Moved)
		place, key, hasData := where(teamID)
		assert.Equal(t, "filesystem", place)
		assert.False(t, hasData)
		got, err := inFiles.GetLogo(ctx, thunderdome.EntityLogoTeam, teamID)
		require.NoError(t, err)
		assert.Equal(t, "in the row", string(got.Data))
		assert.True(t, exists(key))
	})

	t.Run("the sweep keeps a logo that has an owner and removes one whose owner was deleted", func(t *testing.T) {
		_, key, _ := where(teamID)
		age(key)
		sweeper := &storage.Sweeper{DB: d.DB, Store: store, Logger: d.Logger, Grace: time.Hour}

		removed, err := sweeper.Sweep(ctx)
		require.NoError(t, err)
		assert.Zero(t, removed)
		assert.True(t, exists(key))

		_, err = d.DB.Exec(`DELETE FROM thunderdome.team WHERE id = $1`, teamID)
		require.NoError(t, err)
		removed, err = sweeper.Sweep(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, removed)
		assert.False(t, exists(key))
	})
}
