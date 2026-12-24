package sqlschema_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sqlschema"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func read(t *testing.T, file string) *sqlschema.Schema {
	t.Helper()
	script, err := os.ReadFile("testdata/" + file)
	require.NoError(t, err)

	return sqlschema.Parse(string(script))
}

// shapes gives each table's label and each connector as "from startHead-endHead to: text"
func shapes(t *testing.T, s *sqlschema.Schema) (map[string]string, []string) {
	t.Helper()
	spec, _ := s.Diagram(nil, false)
	_, err := diagramlayout.Build(spec)
	require.NoError(t, err)
	tables := map[string]string{}
	names := map[string]string{}
	for _, n := range spec.Nodes {
		name, columns, _ := strings.Cut(n.Text, "\n")
		tables[name], names[n.ID] = columns, name
	}
	var joins []string
	for _, e := range spec.Edges {
		join := names[e.From] + " " + e.StartHead + "-" + e.EndHead + " " + names[e.To]
		if e.Text != "" {
			join += ": " + e.Text
		}
		joins = append(joins, join)
	}

	return tables, joins
}

func TestPostgres(t *testing.T) {
	s := read(t, "pg_dump.sql")
	tables, joins := shapes(t, s)

	require.Len(t, tables, 5)
	assert.Equal(t, "id uuid PK\nemail character varying(320) UQ\nDisplay Name text UQ\ntags text[]\n"+
		"created_at timestamp with time zone", tables["users"])
	assert.Equal(t, "user_id uuid PK FK\nbio text", tables["profiles"])
	assert.Contains(t, tables["billing.orders"], "state order_state\ntotal numeric(10,2)")
	assert.Equal(t, "order_id bigint PK FK\nline_no integer PK\nnote text", tables["billing.lines"])
	assert.ElementsMatch(t, []string{
		"users one-zeroOrOne profiles",
		"users zeroOrOne-zeroOrMany billing.orders: approved_by, user_id",
		"billing.orders one-zeroOrMany billing.lines",
	}, joins)
}

func TestMySQL(t *testing.T) {
	s := read(t, "mysqldump.sql")
	tables, joins := shapes(t, s)

	require.Len(t, tables, 2)
	assert.Equal(t, "id int unsigned PK\nuser_id int FK\nstatus enum('new','paid; done')\nkey varchar(20)\n"+
		"created_at timestamp", tables["orders"])
	assert.Equal(t, "id int PK\nemail varchar(255) UQ", tables["users"])
	assert.Equal(t, []string{"users one-zeroOrMany orders"}, joins)
}

func TestSQLServer(t *testing.T) {
	s := read(t, "ssms.sql")
	tables, joins := shapes(t, s)

	require.Len(t, tables, 3)
	assert.Equal(t, "Id int PK\nName nvarchar(100) UQ\nNotes nvarchar(max)", tables["Customers"])
	assert.Contains(t, tables["sales.Invoices"], "CustomerId int FK\nTotal\nNet decimal(18,2)")
	assert.Equal(t, "Id int PK\nNote nvarchar(10)", tables["Audit"])
	assert.Equal(t, []string{"Customers zeroOrOne-zeroOrMany sales.Invoices"}, joins)
	for _, skipped := range s.Skipped {
		assert.NotEqual(t, sqlschema.Unreadable, skipped.Reason, skipped.Statement)
	}
}

func TestSkipsAndChoices(t *testing.T) {
	s := sqlschema.Parse(`INSERT INTO a VALUES ('secret'); insert into a values (2);
		create table a (id int primary key, a_id int references a, b_id int references elsewhere)
		create table b (a_id int not null references a (id), x text)
		CREATE TABLE broken (`)

	assert.Equal(t, []sqlschema.Skipped{
		{Statement: "INSERT INTO", Reason: sqlschema.Unsupported, Count: 2},
		{Statement: "CREATE TABLE broken", Reason: sqlschema.Unreadable, Count: 1},
	}, s.Skipped)

	spec, notes := s.Diagram(nil, true)
	assert.Equal(t, "b\na_id int FK", spec.Nodes[1].Text)
	assert.Equal(t, []sqlschema.Skipped{
		{Statement: "a", Reason: sqlschema.SelfReference, Count: 1},
		{Statement: "a → elsewhere", Reason: sqlschema.UnknownTable, Count: 1},
	}, notes)

	spec, _ = sqlschema.Parse("create table shop.a (id int); create table shop.b (id int)").Diagram(nil, false)
	assert.Equal(t, "a\nid int", spec.Nodes[0].Text, "the one schema all are in isn't repeated")

	spec, _ = s.Diagram([]string{"b"}, false)
	assert.Len(t, spec.Nodes, 1)
	assert.Empty(t, spec.Edges)

	wide := "create table w (" + strings.Repeat("a_column_name_of_some_length int,", 200) + "z int)"
	spec, notes = sqlschema.Parse(wide).Diagram(nil, false)
	assert.LessOrEqual(t, len(spec.Nodes[0].Text), thunderdome.DiagramTextMaxLength+20)
	assert.Equal(t, sqlschema.Truncated, notes[0].Reason)
}

func TestHostileInput(t *testing.T) {
	for _, script := range []string{"", "(", ")))", "'", "\"", "[", "$$", "/*", "create table", "create table t",
		"create table t (", "create table t ()", "create table t (,)", "alter table", "create unique index",
		"create table t (a int, foreign key (a) references)", "COPY x FROM stdin;", "DELIMITER", "create table t (primary key)"} {
		spec, _ := sqlschema.Parse(script).Diagram(nil, false)
		require.NoError(t, spec.Validate(), script)
	}
}

func FuzzParse(f *testing.F) {
	for _, file := range []string{"pg_dump.sql", "mysqldump.sql", "ssms.sql"} {
		script, err := os.ReadFile("testdata/" + file)
		require.NoError(f, err)
		f.Add(string(script))
	}
	f.Fuzz(func(t *testing.T, script string) {
		spec, _ := sqlschema.Parse(script).Diagram(nil, false)
		if len(spec.Nodes) <= thunderdome.DiagramMaxNodes {
			assert.NoError(t, spec.Validate())
		}
	})
}
