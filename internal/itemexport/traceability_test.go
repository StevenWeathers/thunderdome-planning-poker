package itemexport

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWriteTraceability(t *testing.T) {
	item := func(key string, title string, status string) thunderdome.LinkedItem {
		return thunderdome.LinkedItem{ItemKey: key, Title: title, Status: thunderdome.LinkedItemStatus{Name: status}}
	}
	report := &thunderdome.Traceability{
		Requirements: []*thunderdome.TraceRequirement{
			{
				LinkedItem: item("REQ-1", "=Sign in", "Approved"), ReleaseName: "1.0", WorkTotal: 2, WorkDone: 1,
				Progress: 50, Verified: true, Gap: thunderdome.TraceGapWorkNotDone,
				Work: []*thunderdome.TraceWork{{LinkedItem: item("APP-1", "", "")}, {LinkedItem: item("APP-2", "", "")}},
			},
			{LinkedItem: item("REQ-2", "Export", "Draft"), Gap: thunderdome.TraceGapNoWork, Verdict: thunderdome.TestVerdictNotRun},
		},
		WithoutRequirement: []*thunderdome.LinkedItem{{ItemKey: "APP-3", Title: "Tidy up", Status: thunderdome.LinkedItemStatus{Name: "To do"}}},
	}

	var out bytes.Buffer
	require.NoError(t, WriteTraceability(&out, report))
	require.True(t, strings.HasPrefix(out.String(), byteOrderMark))
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(out.String(), byteOrderMark))).ReadAll()
	require.NoError(t, err)

	assert.Equal(t, traceabilityHeader, rows[0])
	assert.Equal(t, []string{"REQ-1", "'=Sign in", "requirement", "Approved", "1.0", "APP-1; APP-2", "1/2", "50%", "yes",
		thunderdome.TraceGapWorkNotDone, ""}, rows[1], "formulas are defused")
	assert.Equal(t, []string{"REQ-2", "Export", "requirement", "Draft", "", "", "0/0", "0%", "",
		thunderdome.TraceGapNoWork, "Not run"}, rows[2])
	assert.Equal(t, []string{"APP-3", "Tidy up", "work", "To do", "", "", "", "", "", thunderdome.TraceGapNoRequirement, ""},
		rows[3])
}
