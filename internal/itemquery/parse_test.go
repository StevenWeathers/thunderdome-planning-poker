package itemquery

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestParse(t *testing.T) {
	q, err := Parse(`type in (Bug, Story) AND priority = High AND (assignee = me() OR reporter = me()) AND updated >= -7d ORDER BY priority DESC, updated`)
	require.NoError(t, err)
	and, ok := q.Where.(And)
	require.True(t, ok)
	require.Len(t, and.Terms, 4)
	in := and.Terms[0].(Cond)
	assert.Equal(t, OpIn, in.Op)
	assert.Equal(t, "Story", in.Values[1].Text)
	or := and.Terms[2].(Or)
	assert.Equal(t, KindFunc, or.Terms[0].(Cond).Values[0].Kind)
	rel := and.Terms[3].(Cond).Values[0]
	assert.Equal(t, KindRelative, rel.Kind)
	assert.Equal(t, -7, rel.Amount)
	assert.Equal(t, byte('d'), rel.Unit)
	assert.Equal(t, []OrderTerm{{Field: "priority", Descending: true, Pos: 110}, {Field: "updated", Pos: 125}}, q.Order)
	assert.Equal(t, 5, Conditions(q.Where))
}

func TestParseShapes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		op    string
		field string
	}{
		{"quoted value", `status = "In review"`, OpEq, "status"},
		{"quoted field", `"Customer tier" != Gold`, OpNe, "Customer tier"},
		{"contains", `title ~ login`, OpContains, "title"},
		{"not in", `label NOT IN (wontfix)`, OpNotIn, "label"},
		{"empty", `assignee is empty`, OpEmpty, "assignee"},
		{"not empty", `endDate IS NOT EMPTY`, OpNotEmpty, "endDate"},
		{"lower case keywords", `points >= 3 and points <= 8`, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, err := Parse(tt.input)
			require.NoError(t, err)
			if c, ok := q.Where.(Cond); ok {
				assert.Equal(t, tt.op, c.Op)
				assert.Equal(t, tt.field, c.Field)
			}
		})
	}
}

func TestParseOnlyOrder(t *testing.T) {
	q, err := Parse("ORDER BY created DESC")
	require.NoError(t, err)
	assert.Nil(t, q.Where)
	assert.Len(t, q.Order, 1)

	q, err = Parse("   ")
	require.NoError(t, err)
	assert.Nil(t, q.Where)
}

func TestParsePrecedence(t *testing.T) {
	q, err := Parse(`a = 1 OR b = 2 AND NOT c = 3`)
	require.NoError(t, err)
	or := q.Where.(Or)
	require.Len(t, or.Terms, 2)
	and := or.Terms[1].(And)
	_, ok := and.Terms[1].(Not)
	assert.True(t, ok)
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		position int
		message  string
	}{
		{"no operator", `status Done`, 7, "Expected an operator"},
		{"no value", `status =`, 8, "Expected a value"},
		{"open quote", `status = "Done`, 9, "Quote is never closed"},
		{"open bracket", `(status = Done`, 14, "Expected )"},
		{"extra", `status = Done )`, 14, "Unexpected"},
		{"dangling and", `status = Done AND`, 17, "Expected a field name"},
		{"bad character", `status = Done; DROP`, 13, "Unexpected character"},
		{"bad bang", `status ! Done`, 7, "Expected !="},
		{"in without list", `status in Done`, 10, "Expected ( to start"},
		{"order without by", `ORDER status`, 6, "Expected BY"},
		{"function arguments", `assignee = me(x)`, 14, "no arguments"},
		{"empty keyword", `assignee is`, 11, "Expected EMPTY"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.input)
			var qe *thunderdome.ItemQueryError
			require.True(t, errors.As(err, &qe), "got %v", err)
			assert.Equal(t, tt.position, qe.Position)
			assert.Contains(t, qe.Message, tt.message)
		})
	}
}

func TestParseLimits(t *testing.T) {
	_, err := Parse(strings.Repeat("a", MaxLength+1))
	assert.Error(t, err)

	many := strings.Repeat("a = 1 AND ", MaxConditions) + "a = 1"
	_, err = Parse(many)
	assert.Error(t, err)

	nested := strings.Repeat("(", MaxDepth+1) + "a = 1" + strings.Repeat(")", MaxDepth+1)
	_, err = Parse(nested)
	assert.Error(t, err)

	_, err = Parse(strings.Repeat("NOT ", MaxDepth+1) + "a = 1")
	assert.Error(t, err)

	_, err = Parse("a = 1 ORDER BY a, b, c, d")
	assert.Error(t, err)

	values := make([]string, MaxValues+1)
	for i := range values {
		values[i] = "x"
	}
	_, err = Parse("a in (" + strings.Join(values, ",") + ")")
	assert.Error(t, err)
}
