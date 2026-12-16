package itemexport

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWrite(t *testing.T) {
	created := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	score := 12.5
	items := []*thunderdome.ExportedItem{{
		Key: "APP-1", Title: `=HYPERLINK("x")`, Description: "<p>One, \"two\"</p>\n<p>سلام</p>",
		Assignees: []string{"Sam", "Alex"}, Labels: []string{"api"}, CreatedAt: created, UpdatedAt: created,
		TechDebt: true, DebtImpact: "high", Score: &score,
		CustomFields: []thunderdome.ExportedCustomField{
			{Name: "Customer", Type: thunderdome.CustomFieldText, Value: "=Acme"},
			{Name: "Delta", Type: thunderdome.CustomFieldNumber, Value: "-5"},
			{Name: "Urgent", Type: thunderdome.CustomFieldCheckbox, Value: "false"},
		},
	}}
	write := func(t *testing.T, format Format) string {
		var out bytes.Buffer
		require.NoError(t, Write(&out, format, items))

		return out.String()
	}

	t.Run("csv", func(t *testing.T) {
		out := write(t, CSV)
		require.True(t, strings.HasPrefix(out, byteOrderMark))

		rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(out, byteOrderMark))).ReadAll()
		require.NoError(t, err)
		require.Len(t, rows, 2)
		values := map[string]string{}
		for index, name := range rows[0] {
			values[name] = rows[1][index]
		}
		assert.Equal(t, "APP-1", values["Key"])
		assert.Equal(t, `'=HYPERLINK("x")`, values["Title"], "formulas are defused")
		assert.Equal(t, items[0].Description, values["Description"])
		assert.Equal(t, "Sam; Alex", values["Assignees"])
		assert.Equal(t, "'=Acme", values["Customer"], "text is defused")
		assert.Equal(t, "-5", values["Delta"], "numbers are not")
		assert.Equal(t, "false", values["Urgent"])
		assert.Equal(t, "2026-03-04T05:06:07Z", values["Created"])
		assert.Empty(t, values["Archived"])
		assert.Equal(t, "yes", values["Tech Debt"])
		assert.Equal(t, "high", values["Debt Impact"])
		assert.Empty(t, values["Debt Effort"])
		assert.Equal(t, "12.5", values["Score"])
	})

	t.Run("json", func(t *testing.T) {
		out := write(t, JSON)
		assert.Contains(t, out, "<p>One")

		var read []*thunderdome.ExportedItem
		require.NoError(t, json.Unmarshal([]byte(out), &read))
		assert.Equal(t, items, read)
	})

	t.Run("xml", func(t *testing.T) {
		out := write(t, XML)
		assert.True(t, strings.HasPrefix(out, "<?xml"))
		assert.NotContains(t, out, "archivedAt")

		var read struct {
			Items []*thunderdome.ExportedItem `xml:"item"`
		}
		require.NoError(t, xml.Unmarshal([]byte(out), &read))
		assert.Equal(t, items, read.Items)
	})

	t.Run("unknown format", func(t *testing.T) {
		assert.Error(t, Write(&bytes.Buffer{}, "yaml", items))
	})
}
