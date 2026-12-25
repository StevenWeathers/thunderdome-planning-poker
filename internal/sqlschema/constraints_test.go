package sqlschema_test

import (
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sqlschema"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const constrained = `
create table users (
	id uuid primary key default gen_random_uuid(),
	email varchar(320) not null default 'a@b' check (email like '%@%'),
	referrer uuid references users on delete set null,
	created timestamptz not null default now(),
	age int,
	constraint adult check (age is null or age >= 18),
	unique (email, age)
);
create table posts (
	id serial primary key,
	author uuid not null references users(id) on delete cascade on update restrict,
	title text default null
);
create index posts_author on posts (author);
create index lowered on users (lower(email));`

func TestConstraintsRoundTrip(t *testing.T) {
	schema := sqlschema.Parse(constrained)
	spec, skipped := schema.Diagram(nil, false)
	assert.Empty(t, skipped)

	users := spec.Nodes[0]
	assert.Equal(t, "users\nid uuid PK\nemail varchar(320) UQ1 NN\nreferrer uuid FK\ncreated timestamptz NN\nage int UQ1",
		users.Text)
	require.NotNil(t, users.Table)
	assert.Equal(t, map[string]string{"id": "gen_random_uuid()", "email": "'a@b'", "created": "now()"}, users.Table.Defaults)
	assert.Equal(t, []string{"email like '%@%'", "age is null or age >= 18"}, users.Table.Checks)
	assert.Equal(t, []thunderdome.DiagramKey{{Columns: []string{"referrer"}, OnDelete: "setNull"}}, users.Table.Keys)
	assert.Equal(t, []thunderdome.DiagramIndex{{Columns: []string{"author"}}}, spec.Nodes[1].Table.Indexes)
	assert.Equal(t, "cascade", spec.Edges[0].Keys[0].OnDelete)

	require.NoError(t, spec.Validate())
	data, err := diagramlayout.Build(spec)
	require.NoError(t, err)

	out := sqlschema.Export(data, nil, sqlschema.PostgreSQL)
	assert.Empty(t, out.Problems)
	for _, statement := range []string{
		`"id" uuid NOT NULL DEFAULT gen_random_uuid()`,
		`"email" varchar(320) NOT NULL DEFAULT 'a@b'`,
		`"created" timestamptz NOT NULL DEFAULT now()`,
		`CHECK (email like '%@%')`,
		`UNIQUE ("email", "age")`,
		`CREATE INDEX "posts_author_idx" ON "posts" ("author");`,
		`ALTER TABLE "users" ADD FOREIGN KEY ("referrer") REFERENCES "users" ("id") ON DELETE SET NULL;`,
		`REFERENCES "users" ("id") ON DELETE CASCADE ON UPDATE RESTRICT;`,
	} {
		assert.Contains(t, out.SQL, statement)
	}

	mysql := sqlschema.Export(data, nil, sqlschema.MySQL)
	assert.Contains(t, mysql.SQL, "DEFAULT (uuid())")
	assert.Contains(t, mysql.SQL, "DEFAULT CURRENT_TIMESTAMP(6)")
}

func TestExpressionsCannotLeaveTheirPlace(t *testing.T) {
	for name, value := range map[string]string{
		"a second statement": "0); DROP TABLE users; --",
		"a comment":          "0 --",
		"a block comment":    "0 /* x",
		"another column":     "0, evil int",
		"closing the table":  "0) , (1",
		"an open quote":      "'abc",
		"a backslash":        `E'\'' ; drop table x`,
		"a dollar quote":     "$$;$$",
		"a semicolon":        "1;",
	} {
		t.Run(name, func(t *testing.T) {
			out := sqlschema.Export(thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{{
				ID: "a", Type: "table", Text: "t\nn int",
				Table: &thunderdome.DiagramTableDetail{Defaults: map[string]string{"n": value}, Checks: []string{value}},
			}}}, nil, sqlschema.PostgreSQL)

			assert.NotContains(t, out.SQL, value)
			assert.NotContains(t, out.SQL, "DEFAULT")
			assert.NotContains(t, out.SQL, "CHECK")
			assert.Len(t, out.Problems, 2)
		})
	}
}
