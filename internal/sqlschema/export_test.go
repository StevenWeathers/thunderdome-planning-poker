package sqlschema

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func drawingOf(t *testing.T, script string) thunderdome.DiagramData {
	t.Helper()
	spec, _ := Parse(script).Diagram(nil, false)
	data, err := diagramlayout.Build(spec)
	require.NoError(t, err)

	return data
}

func TestExportRoundTrip(t *testing.T) {
	script := `
CREATE TABLE customers (id uuid PRIMARY KEY, email character varying(320) NOT NULL UNIQUE, born timestamp with time zone);
CREATE TABLE products (sku text, region char(2), price numeric(10,2) NOT NULL, tags text[], code int UNIQUE,
  PRIMARY KEY (sku, region));
CREATE TABLE orders (
  id bigserial PRIMARY KEY,
  billing uuid NOT NULL REFERENCES customers,
  shipping uuid REFERENCES customers (id),
  referrer varchar(320) REFERENCES customers (email),
  sku text NOT NULL,
  region char(2) NOT NULL,
  product_code int REFERENCES products (code),
  UNIQUE (billing, sku),
  FOREIGN KEY (sku, region) REFERENCES products (sku, region)
);
CREATE TABLE audit.entries (id int PRIMARY KEY, order_id bigint NOT NULL REFERENCES orders);`
	data := drawingOf(t, script)

	exported := Export(data, nil)
	assert.Empty(t, exported.Problems)
	assert.Equal(t, 4, exported.Tables)
	for _, want := range []string{
		`CREATE SCHEMA IF NOT EXISTS "audit";`, `CREATE TABLE "audit"."entries" (`, // only keys say whether a column is required, which the drawing doesn't
		`"email" character varying(320),`, `"order_id" bigint NOT NULL,`, `UNIQUE ("billing", "sku")`,
		`PRIMARY KEY ("sku", "region")`,
		`ALTER TABLE "orders" ADD FOREIGN KEY ("billing") REFERENCES "customers" ("id");`,
		`ALTER TABLE "orders" ADD FOREIGN KEY ("shipping") REFERENCES "customers" ("id");`,
		`ALTER TABLE "orders" ADD FOREIGN KEY ("referrer") REFERENCES "customers" ("email");`,
		`ALTER TABLE "orders" ADD FOREIGN KEY ("sku", "region") REFERENCES "products" ("sku", "region");`,
		`ALTER TABLE "orders" ADD FOREIGN KEY ("product_code") REFERENCES "products" ("code");`,
	} {
		assert.Contains(t, exported.SQL, want)
	}

	// read again it draws the same tables and connectors
	again := drawingOf(t, exported.SQL)
	labels := func(d thunderdome.DiagramData) []string {
		var out []string
		for _, n := range d.Nodes {
			out = append(out, n.Text)
		}

		return out
	}
	assert.ElementsMatch(t, labels(data), labels(again))
	assert.Len(t, again.Edges, len(data.Edges))
}

func TestExportByHand(t *testing.T) {
	table := func(id string, lines ...string) thunderdome.DiagramNode {
		return thunderdome.DiagramNode{ID: id, Type: "table", Text: strings.Join(lines, "\n")}
	}
	link := func(from, to, text, start, end string) thunderdome.DiagramEdge {
		return thunderdome.DiagramEdge{ID: from + to, From: from, To: to, Text: text, StartHead: start, EndHead: end}
	}
	data := thunderdome.DiagramData{
		Nodes: []thunderdome.DiagramNode{
			table("u", "users", "id int PK"),
			table("p", "posts", "id int PK", "author int FK", "editor int FK", "… +2"),
			table("c", "comments", "post int FK", "body", "kind enum('a')", "post int"),
			table("x", "tags", `na"me text`),
			{ID: "s", Type: "server", Text: "API"},
		},
		Edges: []thunderdome.DiagramEdge{
			link("u", "p", "", "one", "zeroOrMany"),
			link("p", "u", "editor", "zeroOrMany", "zeroOrOne"),
			link("c", "p", "", "zeroOrMany", "one"),
			link("u", "x", "", "zeroOrMany", "oneOrMany"),
		},
	}

	exported := Export(data, nil)
	assert.Contains(t, exported.SQL, `ALTER TABLE "posts" ADD FOREIGN KEY ("editor") REFERENCES "users" ("id");`)
	assert.Contains(t, exported.SQL, `ALTER TABLE "posts" ADD FOREIGN KEY ("author") REFERENCES "users" ("id");`,
		"the one column left for the one connector that says nothing")
	assert.Contains(t, exported.SQL, `ALTER TABLE "comments" ADD FOREIGN KEY ("post") REFERENCES "posts" ("id");`)
	assert.Contains(t, exported.SQL, `"post" int NOT NULL`)
	assert.Contains(t, exported.SQL, `"na""me" text`)
	assert.ElementsMatch(t, []Problem{
		{"posts", Hidden}, {"comments.body", NoType}, {"comments.kind", UnknownType}, {"comments.post", Repeated},
		{"users → tags", ManyToMany},
	}, exported.Problems)

	chosen := Export(data, []string{"p"})
	assert.Equal(t, 1, chosen.Tables)
	assert.NotContains(t, chosen.SQL, "ALTER")
	assert.Contains(t, chosen.Problems, Problem{"posts → users", NotIncluded})
}

// text in a shape can't add a statement
func TestExportIsOnlyTables(t *testing.T) {
	data := thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{{ID: "a", Type: "table", Text: "" +
		"t\"; DROP TABLE users; --\n" +
		"c\"); int\n" +
		"d int); DROP TABLE users; --\n" +
		"e text DEFAULT 'x'"}}}

	exported := Export(data, nil)
	assert.Equal(t, "-- 1 tables, written for PostgreSQL from a Thunderdome diagram\n\n"+
		"CREATE TABLE \"t\"\"; DROP TABLE users; --\" (\n  \"c\"\");\" int\n);\n", exported.SQL)
	assert.Len(t, exported.Problems, 2)
	parsed := Parse(exported.SQL)
	assert.Len(t, parsed.Tables, 1)
	assert.Empty(t, parsed.Skipped)
}
