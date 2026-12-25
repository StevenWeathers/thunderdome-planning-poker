package mermaid

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// drawn writes what was read as a line each, shapes by their text
func drawn(spec thunderdome.DiagramSpec) []string {
	names := map[string]string{}
	var out []string
	for _, n := range spec.Nodes {
		names[n.ID] = strings.ReplaceAll(n.Text, "\n", "|")
	}
	for _, n := range spec.Nodes {
		line := n.Type + " " + names[n.ID]
		if n.Parent != "" {
			line += " in " + names[n.Parent]
		}
		out = append(out, line)
	}
	for _, e := range spec.Edges {
		from, _, _ := strings.Cut(names[e.From], "|")
		to, _, _ := strings.Cut(names[e.To], "|")
		link := from + " > " + to + " " + e.Arrows
		if e.Dashed {
			link += " dashed"
		}
		if e.StartHead != "" {
			link += " " + e.StartHead + "/" + e.EndHead
		}
		if e.Text != "" {
			link += " : " + e.Text
		}
		out = append(out, link)
	}

	return out
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		drawn   []string
		skipped []Skipped
	}{
		{
			name: "a flowchart's shapes and connectors",
			text: `flowchart LR
  %% a comment
  A[Start] --> B{Valid?}
  B -->|yes| C[(Orders)]; B -- no --> D([Stop])
  C -.-> E((Done)) & F(Log)
  F === G["Says [this]<br/>and that"]
  D <--> A
  A ~~~ E`,
			drawn: []string{
				"rectangle Start", "diamond Valid?", "database Orders", "rounded Stop", "ellipse Done", "rounded Log",
				"rectangle Says [this]|and that",
				"Start > Valid? end", "Valid? > Orders end : yes", "Valid? > Stop end : no", "Orders > Done end dashed",
				"Orders > Log end dashed", "Log > Says [this] none", "Stop > Start both",
			},
		},
		{
			name: "chains, classes and a fence",
			text: "```mermaid\ngraph TD;\n  api-gw:::hot-->svc.v2-->db[(db)]\n```",
			drawn: []string{
				"rectangle api-gw", "rectangle svc.v2", "database db", "api-gw > svc.v2 end", "svc.v2 > db end",
			},
		},
		{
			name: "subgraphs hold what is first named in them",
			text: `flowchart TB
  client --> back
  subgraph back [Back end]
    direction LR
    api --> db
    subgraph Workers
      job
    end
  end`,
			drawn: []string{
				"group Back end", "group Workers in Back end", "rectangle client", "rectangle api in Back end",
				"rectangle db in Back end", "rectangle job in Workers",
				"client > Back end end", "api > db end",
			},
		},
		{
			name: "says what it left",
			text: `flowchart LR
  A --> A
  classDef hot fill:#f00
  class A hot
  A ??? B
  C[open --> D
  end`,
			drawn:   []string{"rectangle A"},
			skipped: []Skipped{{2, SelfLink}, {3, Styling}, {4, Styling}, {5, Unreadable}, {6, Unreadable}, {7, Unreadable}},
		},
		{
			name: "entities, their attributes and relationships",
			text: `---
title: Shop
---
erDiagram
  CUSTOMER ||--o{ ORDER : places
  ORDER }|..o| "Delivery address" : "ships to"
  CUSTOMER {
    int id PK
    string email UK "their own"
    varchar(20) code PK, FK
    nonsense
  }
  p[Person]
  ORDER ||--|| ORDER : follows`,
			drawn: []string{
				"table CUSTOMER|id int PK|email string UQ|code varchar(20) PK FK", "table ORDER", "table Delivery address",
				"table Person",
				"CUSTOMER > ORDER none one/zeroOrMany : places",
				"ORDER > Delivery address none dashed oneOrMany/zeroOrOne : ships to",
			},
			skipped: []Skipped{{9, Comment}, {11, Unreadable}, {14, SelfLink}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec, skipped, err := Parse(tt.text)
			require.NoError(t, err)
			assert.Equal(t, tt.drawn, drawn(spec))
			if tt.skipped == nil {
				tt.skipped = []Skipped{}
			}
			assert.Equal(t, tt.skipped, skipped)
			data, err := diagramlayout.Build(spec)
			require.NoError(t, err)
			assert.Len(t, data.Nodes, len(spec.Nodes))
		})
	}
}

func TestParseRefuses(t *testing.T) {
	_, _, err := Parse("sequenceDiagram\n  A->>B: hi")
	assert.ErrorIs(t, err, ErrType)
	assert.ErrorContains(t, err, "sequenceDiagram")
	_, _, err = Parse("  \n%% nothing")
	assert.ErrorIs(t, err, ErrType)
	_, _, err = Parse("flowchart LR\n" + strings.Repeat("a", MaxBytes))
	assert.ErrorIs(t, err, ErrTooLarge)
	var many strings.Builder
	many.WriteString("flowchart LR\n")
	for i := range thunderdome.DiagramMaxNodes + 1 {
		many.WriteString("n" + strings.Repeat("x", i%7) + string(rune('a'+i%26)) + string(rune('A'+i/26)) + "\n")
	}
	_, _, err = Parse(many.String())
	assert.ErrorIs(t, err, ErrTooLarge)
}

// a few lines must not be able to take long to read
func TestParseStaysQuick(t *testing.T) {
	start := time.Now()
	for _, text := range []string{
		"flowchart LR\n" + strings.Repeat("a&", 20000) + "b-->" + strings.Repeat("c&", 20000) + "d",
		"flowchart LR\na" + strings.Repeat("-->b", 30000),
		"flowchart LR\na" + strings.Repeat(" -- x", 30000),
		"flowchart LR\n" + strings.Repeat("a[", 90000),
		"erDiagram\nA {\n" + strings.Repeat("int id\n", 25000),
	} {
		_, _, _ = Parse(text)
	}
	assert.Less(t, time.Since(start), 10*time.Second)
}

func FuzzParse(f *testing.F) {
	f.Add("flowchart LR\n A[x] -->|y| B{z}\n subgraph s\n end")
	f.Add("erDiagram\n A ||--o{ B : has\n A {\n int id PK\n }")
	f.Fuzz(func(t *testing.T, text string) {
		spec, _, err := Parse(text)
		if err == nil {
			_, err = diagramlayout.Build(spec)
			require.NoError(t, err)
		}
	})
}
