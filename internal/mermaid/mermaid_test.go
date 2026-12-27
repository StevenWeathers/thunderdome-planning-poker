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
			name:  "a subgraph named again inside itself stays where it was",
			text:  "flowchart\nsubgraph a\nsubgraph b\nsubgraph a",
			drawn: []string{"group a", "group b in a"},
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
		{
			name: "classes, their members and relationships",
			text: `classDiagram
  direction LR
  Animal <|-- Duck
  Customer "1" --> "*" Ticket : buys
  Car *-- Wheel
  Team o-- Player
  Order ..> Invoice
  Shape <|.. Square
  Left -- Right
  class Animal {
    <<abstract>>
    +int age
    +name: String
    +mate(Animal other, int times) bool
    -run()$
  }
  Duck : +swim()
  <<interface>> Shape
  class Box~T~["A box"]:::hot
  Duck <|-- Duck
  style Duck fill:#f00
  what is this`,
			drawn: []string{
				"table Animal|«abstract»|+age int|+name String|+mate(other:Animal,times:int) bool|-run()",
				"table Duck|+swim()", "table Customer", "table Ticket", "table Car", "table Wheel", "table Team",
				"table Player", "table Order", "table Invoice", "table Shape|«interface»", "table Square", "table Left",
				"table Right", "table A box",
				"Animal > Duck none triangle/none",
				"Customer > Ticket none none/open : 1 buys *",
				"Car > Wheel none diamondFilled/none",
				"Team > Player none diamond/none",
				"Order > Invoice none dashed none/open",
				"Shape > Square none dashed triangle/none",
				"Left > Right none none/none",
			},
			skipped: []Skipped{{19, Styling}, {20, SelfLink}, {21, Styling}, {22, Unreadable}},
		},
		{
			name: "namespaces and notes of a class diagram",
			text: `classDiagram-v2
  namespace Shop {
    class Cart
    class Item {
    }
  }
  Cart --> Item
  note for Cart "Kept a day<br>then emptied"
  note "A sketch"`,
			drawn: []string{
				"group Shop", "table Cart in Shop", "table Item in Shop", "note Kept a day|then emptied", "note A sketch",
				"Cart > Item none none/open", "Kept a day > Cart none dashed",
			},
		},
		{
			name: "states and their transitions",
			text: `stateDiagram-v2
  direction LR
  [*] --> Still
  Still --> Moving : push
  Moving --> Crash:::bad
  Crash --> [*]
  state "Coming to rest" as Slowing
  Moving --> Slowing
  Slowing : brakes on
  state check <<choice>>
  state split <<fork>>
  state merge <<join>>
  Still --> check
  Still --> Still : waits
  classDef bad fill:red
  class Crash bad
  Still -> nowhere
  merge : joins up`,
			drawn: []string{
				"ellipse ●", "rounded Still", "rounded Moving", "rounded Crash", "ellipse ◉",
				"rounded Coming to rest|brakes on", "diamond check", "rectangle split", "rectangle joins up",
				"● > Still end", "Still > Moving end : push", "Moving > Crash end", "Crash > ◉ end",
				"Moving > Coming to rest end", "Still > check end",
			},
			skipped: []Skipped{{5, Styling}, {14, SelfLink}, {15, Styling}, {16, Styling}, {17, Unreadable}},
		},
		{
			name: "composite states and notes of a state diagram",
			text: `stateDiagram
  [*] --> Active
  state Active {
    [*] --> Idle
    --
    Idle --> [*]
    state "Busy now" as Busy {
      Working
    }
  }
  note right of Active : has parts
  note left of Idle
    Nothing to do
    until asked
  end note`,
			drawn: []string{
				"group Active", "group Busy now in Active", "ellipse ●", "ellipse ● in Active", "rounded Idle in Active",
				"ellipse ◉ in Active", "rounded Working in Busy now", "note has parts", "note Nothing to do|until asked",
				"● > Active end", "● > Idle end", "Idle > ◉ end", "has parts > Active none dashed",
				"Nothing to do > Idle none dashed",
			},
			skipped: []Skipped{{5, Unreadable}},
		},
		{
			name: "class diagram lines that are about it, styled or written on one line",
			text: `classDiagram
  accTitle: My model
  accDescr: About it
  accDescr {
    Several lines
  }
  namespace Shop["The shop"] {
    class Cart{ +int total }
  }
  A:::hot <|-- B
  C --> D:::hot
  Cart:::hot`,
			drawn: []string{
				"group The shop", "table Cart|+total int in The shop", "table A", "table B", "table C", "table D",
				"A > B none triangle/none", "C > D none none/open",
			},
			skipped: []Skipped{{10, Styling}, {11, Styling}, {12, Styling}},
		},
		{
			name: "state diagram lines that are about it, styled or of regions",
			text: `stateDiagram-v2
  accTitle: My machine
  accDescr {
    Hello
  }
  state On {
    [*] --> A:::hot
    --
    [*] --> B
  }`,
			drawn: []string{
				"group On", "ellipse ● in On", "rounded A in On", "ellipse ● in On", "rounded B in On",
				"● > A end", "● > B end",
			},
			skipped: []Skipped{{7, Styling}, {8, Unreadable}},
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
		"classDiagram\nclass A {\n" + strings.Repeat("+int id\n", 24000),
		"classDiagram\nA : " + strings.Repeat("~a", 90000),
		"stateDiagram\nnote left of A\n" + strings.Repeat("x\n", 90000) + "end note",
		"stateDiagram\n" + strings.Repeat("s : more\n", 20000),
	} {
		_, _, _ = Parse(text)
	}
	assert.Less(t, time.Since(start), 10*time.Second)
}

func FuzzParse(f *testing.F) {
	f.Add("flowchart LR\n A[x] -->|y| B{z}\n subgraph s\n end")
	f.Add("erDiagram\n A ||--o{ B : has\n A {\n int id PK\n }")
	f.Add("classDiagram\n namespace n {\n class A~T~ {\n <<x>>\n +f(int a) b\n }\n }\n A \"1\" <|-- B : has\n note for A \"x\"")
	f.Add("stateDiagram-v2\n [*] --> A\n state A {\n state B {\n state A {\n }\n }\n }\n note left of B\n x\n end note")
	f.Fuzz(func(t *testing.T, text string) {
		spec, _, err := Parse(text)
		if err == nil {
			_, err = diagramlayout.Build(spec)
			require.NoError(t, err)
		}
	})
}
