package db_test

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSeededRetroTemplates(t *testing.T) {
	d := testDB(t)

	// the rules a template made by hand has to follow
	columnName := regexp.MustCompile(`^[a-z]{1,16}$`)
	colors := map[string]bool{"": true, "red": true, "blue": true, "green": true, "yellow": true, "purple": true, "teal": true, "orange": true}
	icons := map[string]bool{"": true, "smiley": true, "frown": true, "question": true, "angry": true}

	rows, err := d.DB.Query(`SELECT name, is_public, format FROM thunderdome.retro_template WHERE is_public = true`)
	require.NoError(t, err)
	defer rows.Close()

	found := map[string]bool{}
	for rows.Next() {
		var code string
		var public bool
		var raw []byte
		require.NoError(t, rows.Scan(&code, &public, &raw))
		found[code] = true

		var format struct {
			Columns []struct {
				Name  string `json:"name"`
				Label string `json:"label"`
				Color string `json:"color"`
				Icon  string `json:"icon"`
			} `json:"columns"`
		}
		require.NoError(t, json.Unmarshal(raw, &format), code)
		assert.GreaterOrEqual(t, len(format.Columns), 2, code)
		assert.LessOrEqual(t, len(format.Columns), 5, code)
		names := map[string]bool{}
		for _, c := range format.Columns {
			assert.Regexp(t, columnName, c.Name, code)
			assert.NotEmpty(t, c.Label, code)
			assert.True(t, colors[c.Color], "%s color %q", code, c.Color)
			assert.True(t, icons[c.Icon], "%s icon %q", code, c.Icon)
			assert.False(t, names[c.Name], "%s repeats %s", code, c.Name)
			names[c.Name] = true
		}
	}
	require.NoError(t, rows.Err())

	for _, code := range []string{"Worked/Improvements/Questions", "Start/Stop/Continue", "Mad/Sad/Glad", "Drop/Add/Keep/Improve", "Liked/Learned/Lacked/Longed for",
		"Sailboat", "Starfish", "Rose/Bud/Thorn"} {
		assert.True(t, found[code], "missing public template %s", code)
	}
}
