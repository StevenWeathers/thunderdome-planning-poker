package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (f shoutoutFixture) value(t *testing.T, name string) string {
	t.Helper()
	value, err := f.s.CompanyValueCreate(context.Background(), f.org.ID, name)
	require.NoError(t, err)

	return value.ID
}

// names of the values each entry of the feed carries, filtered to one value when given
func (f shoutoutFixture) carried(t *testing.T, viewer string, valueID string) [][]string {
	t.Helper()
	entries, count, err := f.s.ShoutoutFeed(context.Background(), viewer, "", "", valueID, false, 20, 0)
	require.NoError(t, err)
	assert.Equal(t, len(entries), count)
	found := make([][]string, 0, len(entries))
	for _, entry := range entries {
		names := make([]string, 0, len(entry.Values))
		for _, value := range entry.Values {
			names = append(names, value.Name)
		}
		found = append(found, names)
	}

	return found
}

func TestCompanyValuesList(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()
	care := f.value(t, "  Care ")
	f.value(t, "Boldness")

	_, err := f.s.CompanyValueCreate(ctx, f.org.ID, "care")
	assert.ErrorIs(t, err, thunderdome.ErrCompanyValueExists)
	_, err = f.s.CompanyValueCreate(ctx, f.org.ID, " ")
	assert.ErrorIs(t, err, thunderdome.ErrCompanyValueInvalid)
	assert.ErrorIs(t, f.s.CompanyValueUpdate(ctx, f.org.ID, care, "boldness"), thunderdome.ErrCompanyValueExists)

	// another organization's value is out of reach
	other := insertID(t, f.d, `INSERT INTO thunderdome.organization (name) VALUES ('Other') RETURNING id`)
	assert.ErrorIs(t, f.s.CompanyValueUpdate(ctx, other, care, "Mine"), thunderdome.ErrCompanyValueNotFound)
	assert.ErrorIs(t, f.s.CompanyValueDelete(ctx, other, care), thunderdome.ErrCompanyValueNotFound)

	require.NoError(t, f.s.CompanyValueDelete(ctx, f.org.ID, care))
	values, err := f.s.CompanyValues(ctx, f.org.ID)
	require.NoError(t, err)
	require.Len(t, values, 1)
	assert.Equal(t, "Boldness", values[0].Name)
	assert.Equal(t, care, f.value(t, "Care"), "adding it again brings it back")

	// a removed name is free to rename to, and is then taken
	require.NoError(t, f.s.CompanyValueDelete(ctx, f.org.ID, care))
	require.NoError(t, f.s.CompanyValueUpdate(ctx, f.org.ID, values[0].ID, "Care"))
	_, err = f.s.CompanyValueCreate(ctx, f.org.ID, "care")
	assert.ErrorIs(t, err, thunderdome.ErrCompanyValueExists)
}

func TestShoutoutsCarryCompanyValues(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()
	care, bold := f.value(t, "Care"), f.value(t, "Bold")
	create := func(author string, audience thunderdome.ShoutoutAudience, values ...string) error {
		_, err := f.s.ShoutoutCreate(ctx, author, audience.Type, audience.ID, []string{f.bob}, "Nice", values)
		return err
	}

	require.NoError(t, create(f.ann, f.team, care, care, bold))
	require.NoError(t, create(f.ann, f.org))
	assert.Equal(t, [][]string{{}, {"Bold", "Care"}}, f.carried(t, f.bob, ""))
	assert.Equal(t, [][]string{{"Bold", "Care"}}, f.carried(t, f.bob, care))

	// a team outside an organization has no values
	_, err := f.s.ShoutoutCreate(ctx, f.ann, f.loose.Type, f.loose.ID, []string{f.stranger}, "Nice", []string{care})
	assert.ErrorIs(t, err, thunderdome.ErrCompanyValueInvalid)

	// removing a value keeps it where it is, but offers it no more
	require.NoError(t, f.s.CompanyValueDelete(ctx, f.org.ID, care))
	assert.Equal(t, [][]string{{"Bold", "Care"}}, f.carried(t, f.bob, care))
	assert.ErrorIs(t, create(f.ann, f.team, care), thunderdome.ErrCompanyValueInvalid)

	audiences, err := f.s.ShoutoutAudiences(ctx, f.ann)
	require.NoError(t, err)
	for _, audience := range audiences {
		if audience.ID == f.loose.ID {
			assert.Empty(t, audience.Values)
		} else {
			require.Len(t, audience.Values, 1, audience.Name)
		}
	}

	// turned off by the department, for it and its teams only
	_, err = f.d.DB.Exec(`INSERT INTO thunderdome.department_hidden_feature (department_id, feature)
		VALUES ($1, 'companyValues')`, f.dept.ID)
	require.NoError(t, err)
	assert.Equal(t, [][]string{{}, {}}, f.carried(t, f.bob, ""))
	assert.Empty(t, f.carried(t, f.bob, bold))
	assert.ErrorIs(t, create(f.ann, f.team, bold), thunderdome.ErrCompanyValueInvalid)
	require.NoError(t, create(f.ann, f.org, bold))
	assert.Equal(t, [][]string{{"Bold"}}, f.carried(t, f.bob, bold))
}
