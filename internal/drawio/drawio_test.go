package drawio

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// file wraps cells as draw.io writes a page of them
func file(cells string) string {
	return `<mxfile><diagram name="Page-1"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>` +
		cells + `</root></mxGraphModel></diagram></mxfile>`
}

func TestParse(t *testing.T) {
	pages, err := Parse([]byte(file(`
		<mxCell id="a" value="Web" style="rounded=0;whiteSpace=wrap;html=1;" vertex="1" parent="1">
			<mxGeometry x="10" y="20" width="120" height="60" as="geometry"/></mxCell>
		<mxCell id="b" value="Orders" style="shape=cylinder3;html=1;" vertex="1" parent="1">
			<mxGeometry x="300" y="20" width="60" height="80" as="geometry"/></mxCell>
		<mxCell id="e" value="reads" style="edgeStyle=orthogonalEdgeStyle;dashed=1;" edge="1" parent="1" source="a" target="b">
			<mxGeometry relative="1" as="geometry"/></mxCell>`)))

	require.NoError(t, err)
	require.Len(t, pages, 1)
	assert.Equal(t, "Page-1", pages[0].Name)
	assert.Equal(t, []thunderdome.DiagramNode{
		{ID: "d1", Type: "rectangle", X: 10, Y: 20, W: 120, H: 60, Text: "Web", Color: "default"},
		{ID: "d2", Type: "database", X: 300, Y: 20, W: 60, H: 80, Text: "Orders", Color: "default"},
	}, pages[0].Data.Nodes)
	assert.Equal(t, []thunderdome.DiagramEdge{
		{ID: "e1", From: "d1", To: "d2", Text: "reads", Route: "elbow", Arrows: "end", Dashed: true},
	}, pages[0].Data.Edges)
	assert.Empty(t, pages[0].Skipped)
}

// packed is a page as draw.io saves it compressed: URL encoded, raw deflate, base64
func packed(t *testing.T, model string) string {
	var out bytes.Buffer
	w, err := flate.NewWriter(&out, flate.BestCompression)
	require.NoError(t, err)
	_, err = w.Write([]byte(url.PathEscape(model)))
	require.NoError(t, err)
	require.NoError(t, w.Close())

	return base64.StdEncoding.EncodeToString(out.Bytes())
}

const one = `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="a" value="Café + 100%" vertex="1" parent="1">` +
	`<mxGeometry width="120" height="60" as="geometry"/></mxCell></root></mxGraphModel>`

func TestParseFiles(t *testing.T) {
	t.Run("compressed and plain pages of one file", func(t *testing.T) {
		pages, err := Parse([]byte(`<mxfile><diagram name="A">` + packed(t, one) + `</diagram><diagram name="B">` + one +
			`</diagram></mxfile>`))

		require.NoError(t, err)
		require.Len(t, pages, 2)
		assert.Equal(t, "A", pages[0].Name)
		assert.Equal(t, "Café + 100%", pages[0].Data.Nodes[0].Text)
		assert.Equal(t, pages[0].Data, pages[1].Data)
	})

	t.Run("a model without a file around it", func(t *testing.T) {
		pages, err := Parse([]byte(one))

		require.NoError(t, err)
		require.Len(t, pages, 1)
		assert.Len(t, pages[0].Data.Nodes, 1)
	})

	manyPages := "<mxfile>" + strings.Repeat("<diagram/>", MaxPages+1) + "</mxfile>"
	bomb := "<mxfile><diagram>" + packed(t, strings.Repeat(" ", 21<<20)) + "</diagram></mxfile>"
	for name, tt := range map[string]struct {
		file string
		want error
	}{
		"not XML":            {"flowchart LR", ErrUnreadable},
		"some other XML":     {"<svg></svg>", ErrUnreadable},
		"no pages":           {"<mxfile></mxfile>", ErrUnreadable},
		"a page not base64":  {"<mxfile><diagram>!!</diagram></mxfile>", ErrUnreadable},
		"a file too large":   {strings.Repeat(" ", MaxBytes+1), ErrTooLarge},
		"too many pages":     {manyPages, ErrTooLarge},
		"inflates too large": {bomb, ErrTooLarge},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(tt.file))

			assert.ErrorIs(t, err, tt.want)
		})
	}

	t.Run("a page of more than a diagram holds", func(t *testing.T) {
		var cells strings.Builder
		for i := range thunderdome.DiagramMaxNodes + 1 {
			fmt.Fprintf(&cells, `<mxCell id="n%d" vertex="1" parent="1"/>`, i)
		}
		pages, err := Parse([]byte(file(cells.String())))

		require.NoError(t, err)
		assert.True(t, pages[0].TooLarge)
		assert.Empty(t, pages[0].Data.Nodes)
	})
}

// drawn reads a page of cells
func drawn(t *testing.T, cells string) Page {
	pages, err := Parse([]byte(file(cells)))
	require.NoError(t, err)
	require.False(t, pages[0].TooLarge)
	require.NoError(t, pages[0].Data.Validate())

	return pages[0]
}

func vertex(id string, value string, style string) string {
	return `<mxCell id="` + id + `" value="` + value + `" style="` + style + `" vertex="1" parent="1">` +
		`<mxGeometry x="0" y="0" width="140" height="90" as="geometry"/></mxCell>`
}

func TestParseShapes(t *testing.T) {
	for style, want := range map[string]string{
		"":                                  "rectangle",
		"rounded=1;html=1;":                 "rounded",
		"ellipse;whiteSpace=wrap;":          "ellipse",
		"rhombus;":                          "diamond",
		"text;html=1;":                      "text",
		"shape=note;":                       "note",
		"shape=cylinder3;":                  "database",
		"ellipse;shape=cloud;":              "cloud",
		"shape=document;":                   "document",
		"shape=umlActor;":                   "user",
		"shape=mxgraph.flowchart.database;": "database",
		"shape=mxgraph.aws4.resourceIcon;resIcon=mxgraph.aws4.lambda;":      "function",
		"shape=mxgraph.aws4.resourceIcon;resIcon=mxgraph.aws4.s3;":          "storage",
		"shape=mxgraph.aws4.resourceIcon;resIcon=mxgraph.aws4.sqs;":         "queue",
		"shape=mxgraph.aws4.resourceIcon;resIcon=mxgraph.aws4.elasticache;": "cache",
		"shape=mxgraph.aws4.resourceIcon;resIcon=mxgraph.aws4.api_gateway;": "gateway",
		"shape=mxgraph.aws4.application_load_balancer;":                     "loadbalancer",
		"shape=mxgraph.cisco.security.firewall;":                            "firewall",
		"shape=mxgraph.aws4.ec2;":                                           "server",
		"image;image=img/lib/azure2/databases/SQL_Database.svg;":            "database",
	} {
		t.Run(want+" "+style, func(t *testing.T) {
			page := drawn(t, vertex("a", "x", style))

			require.Len(t, page.Data.Nodes, 1)
			assert.Equal(t, want, page.Data.Nodes[0].Type)
			assert.Empty(t, page.Skipped)
		})
	}

	t.Run("shapes there is no like of are rectangles, and pictures and turns are lost", func(t *testing.T) {
		page := drawn(t, vertex("a", "", "shape=hexagon;")+vertex("b", "", "triangle;rotation=90;")+
			vertex("c", "Logo", "shape=image;image=data:image/png,AAAA;"))

		for _, node := range page.Data.Nodes {
			assert.Equal(t, "rectangle", node.Type)
		}
		assert.Equal(t, []Skipped{{Shape, 2}, {Rotation, 1}, {Image, 1}}, page.Skipped)
	})

	t.Run("an icon is given room for its label", func(t *testing.T) {
		page := drawn(t, `<mxCell id="a" style="shape=mxgraph.aws4.lambda;" vertex="1" parent="1">`+
			`<mxGeometry x="100" y="100" width="40" height="40" as="geometry"/></mxCell>`)

		node := page.Data.Nodes[0]
		assert.Equal(t, []float64{40, 80, 160, 80}, []float64{node.X, node.Y, node.W, node.H})
	})

	t.Run("colors and sizes are kept", func(t *testing.T) {
		page := drawn(t, vertex("a", "", "fillColor=#DAE8FC;strokeColor=#6c8ebf;")+
			vertex("b", "", "fillColor=#d5e8d4;fontColor=#FF0000;fontSize=18;")+
			vertex("c", "", "fillColor=#ffffff;strokeColor=#000000;fontColor=#000000;fontSize=100;")+
			vertex("d", "", "fillColor=none;strokeColor=#b85450;fontSize=12;")+
			vertex("e", "", "fillColor=#000000;strokeColor=none;fontColor=#ffffff;")+
			vertex("f", "", "fillColor=#dae8fc;strokeColor=#000000;fontColor=#000000;")+
			vertex("g", "", "fillColor=red;strokeColor=default;"))

		colors := [][3]string{}
		sizes := []int{}
		for _, n := range page.Data.Nodes {
			colors = append(colors, [3]string{n.Color, n.StrokeColor, n.TextColor})
			sizes = append(sizes, n.FontSize)
		}
		assert.Equal(t, [][3]string{
			{"#dae8fc", "#6c8ebf", ""},
			// draw.io's usual border is black
			{"#d5e8d4", "#000000", "#ff0000"},
			// white, black and black are draw.io's usual colors, which here follow the theme
			{"default", "", ""},
			{"default", "#b85450", ""},
			{"#000000", "#000000", "#ffffff"},
			{"#dae8fc", "#000000", "#000000"},
			{"default", "", ""},
		}, colors)
		assert.Equal(t, []int{0, 18, 72, 0, 0, 0, 0}, sizes)
	})

	t.Run("labels are read as text", func(t *testing.T) {
		page := drawn(t, vertex("a", "&lt;div&gt;&lt;b&gt;Orders&lt;/b&gt;&lt;/div&gt;&lt;div&gt;A &amp;amp; B&amp;nbsp;C&lt;br&gt;D&lt;/div&gt;", "html=1;")+
			vertex("b", "a &lt;b&gt; c&#10;d", "")+
			`<object id="c" label="%name% (%env%)" placeholders="1" name="API" env="prod" link="https://example.com">`+
			`<mxCell vertex="1" parent="1"><mxGeometry width="80" height="40" as="geometry"/></mxCell></object>`+
			vertex("d", strings.Repeat("x", thunderdome.DiagramTextMaxLength+1), ""))

		assert.Equal(t, "Orders\nA & B C\nD", page.Data.Nodes[0].Text)
		assert.Equal(t, "a <b> c\nd", page.Data.Nodes[1].Text)
		assert.Equal(t, "API (prod)", page.Data.Nodes[2].Text)
		assert.Len(t, page.Data.Nodes[3].Text, thunderdome.DiagramTextMaxLength)
		assert.Equal(t, []Skipped{{Link, 1}, {Truncated, 1}}, page.Skipped)
	})
}

// at is a vertex placed in a parent
func at(id string, parent string, value string, style string, x, y, w, h int, more ...string) string {
	return fmt.Sprintf(`<mxCell id="%s" value="%s" style="%s" vertex="1" parent="%s" %s>`+
		`<mxGeometry x="%d" y="%d" width="%d" height="%d" as="geometry"/></mxCell>`,
		id, value, style, parent, strings.Join(more, " "), x, y, w, h)
}

func TestParseContainers(t *testing.T) {
	t.Run("what is inside is placed where it is drawn", func(t *testing.T) {
		page := drawn(t, at("p", "1", "VPC", "rounded=0;", 100, 100, 400, 300)+
			at("s", "p", "Subnet", "swimlane;", 10, 20, 200, 200)+
			at("a", "s", "API", "", 5, 40, 80, 40)+
			at("l", "1", "Ops", "swimlane;horizontal=0;", 0, 600, 400, 100))

		nodes := page.Data.Nodes
		assert.Equal(t, []string{"group", "swimlane", "rectangle", "lane"},
			[]string{nodes[0].Type, nodes[1].Type, nodes[2].Type, nodes[3].Type})
		assert.Equal(t, []float64{115, 160}, []float64{nodes[2].X, nodes[2].Y})
		assert.Empty(t, page.Skipped)
	})

	t.Run("a group only holds shapes together, unless a connector ends on it", func(t *testing.T) {
		cells := at("g", "1", "", "group", 100, 0, 300, 100) + at("a", "g", "A", "", 0, 0, 80, 40) +
			at("b", "g", "B", "", 200, 0, 80, 40)
		page := drawn(t, cells)

		require.Len(t, page.Data.Nodes, 2)
		assert.NotEmpty(t, page.Data.Nodes[0].Group)
		assert.Equal(t, page.Data.Nodes[0].Group, page.Data.Nodes[1].Group)
		assert.Equal(t, 300.0, page.Data.Nodes[1].X)

		page = drawn(t, cells+at("c", "1", "C", "", 600, 0, 80, 40)+
			`<mxCell id="e" edge="1" parent="1" source="c" target="g"/>`)

		require.Len(t, page.Data.Nodes, 4)
		assert.Equal(t, "group", page.Data.Nodes[0].Type)
		assert.Len(t, page.Data.Edges, 1)
	})

	t.Run("hidden layers and collapsed shapes are left out", func(t *testing.T) {
		page := drawn(t, `<mxCell id="2" parent="0" visible="0"/>`+at("a", "2", "Secret", "", 0, 0, 80, 40)+
			at("c", "1", "Closed", "swimlane;", 0, 0, 120, 30, `collapsed="1"`)+at("d", "c", "Inside", "", 0, 0, 80, 40))

		require.Len(t, page.Data.Nodes, 1)
		assert.Equal(t, "Closed", page.Data.Nodes[0].Text)
		assert.Equal(t, []Skipped{{Hidden, 2}}, page.Skipped)
	})

	t.Run("a table lists its rows, keys last", func(t *testing.T) {
		page := drawn(t, at("t", "1", "orders", "shape=table;childLayout=tableLayout;", 0, 0, 200, 90)+
			at("r2", "t", "", "shape=tableRow;", 0, 60, 200, 30)+
			at("r2a", "r2", "FK", "shape=partialRectangle;", 0, 0, 40, 30)+
			at("r2b", "r2", "customer_id uuid", "shape=partialRectangle;", 40, 0, 160, 30)+
			at("r1", "t", "", "shape=tableRow;", 0, 30, 200, 30)+
			at("r1a", "r1", "PK", "shape=partialRectangle;", 0, 0, 40, 30)+
			at("r1b", "r1", "id int", "shape=partialRectangle;", 40, 0, 160, 30)+
			at("x", "1", "Report", "", 400, 0, 80, 40)+
			`<mxCell id="e" edge="1" parent="1" source="x" target="r2"/>`)

		require.Len(t, page.Data.Nodes, 2)
		assert.Equal(t, "table", page.Data.Nodes[0].Type)
		assert.Equal(t, "orders\nid int PK\ncustomer_id uuid FK", page.Data.Nodes[0].Text)
		require.Len(t, page.Data.Edges, 1)
		assert.Equal(t, "d1", page.Data.Edges[0].To)
		assert.Empty(t, page.Skipped)
	})

	t.Run("a class is a table of its members", func(t *testing.T) {
		page := drawn(t, at("c", "1", "Order", "swimlane;childLayout=stackLayout;", 0, 0, 200, 120)+
			at("m1", "c", "+ id: int", "text;", 0, 26, 200, 26)+at("sep", "c", "", "line;", 0, 52, 200, 8)+
			at("m2", "c", "+ total(): int", "text;", 0, 60, 200, 26))

		require.Len(t, page.Data.Nodes, 1)
		assert.Equal(t, "table", page.Data.Nodes[0].Type)
		assert.Equal(t, "Order\n+ id: int\n+ total(): int", page.Data.Nodes[0].Text)
	})

	t.Run("C4 elements keep their names, technologies and descriptions", func(t *testing.T) {
		c4 := func(id string, kind string, style string) string {
			return `<object id="` + id + `" label="%c4Name%" placeholders="1" c4Name="` + id + `" c4Type="` + kind +
				`" c4Technology="Go" c4Description="Does things"><mxCell style="` + style + `" vertex="1" parent="1">` +
				`<mxGeometry width="200" height="120" as="geometry"/></mxCell></object>`
		}
		page := drawn(t, c4("a", "Person", "shape=mxgraph.c4.person2;")+c4("b", "Software System", "fillColor=#1061B0;")+
			c4("c", "Software System", "fillColor=#8C8496;")+c4("d", "Container", "shape=cylinder3;fillColor=#23A2D9;")+
			c4("e", "Component", "")+c4("f", "SystemScopeBoundary", "")+
			`<object id="r" c4Type="Relationship" c4Description="Calls" c4Technology="HTTPS">`+
			`<mxCell edge="1" parent="1" source="a" target="b"/></object>`)

		types := []string{}
		for _, n := range page.Data.Nodes {
			types = append(types, n.Type)
		}
		assert.Equal(t, []string{"c4Person", "c4System", "c4External", "c4Database", "c4Component", "c4Boundary"}, types)
		node := page.Data.Nodes[0]
		assert.Equal(t, []string{"a", "Go", "Does things", "default"}, []string{node.Text, node.Tech, node.Caption, node.Color})
		assert.Equal(t, "Calls", page.Data.Edges[0].Text)
		assert.Equal(t, "HTTPS", page.Data.Edges[0].Tech)
		assert.Empty(t, page.Skipped)
	})

	t.Run("nesting and placeholders without end are bounded", func(t *testing.T) {
		var cells strings.Builder
		cells.WriteString(at("n0", "n19999", "", "", 1, 1, 10, 10))
		for i := 1; i < 20000; i++ {
			cells.WriteString(at(fmt.Sprintf("n%d", i), fmt.Sprintf("n%d", i-1), "", "", 1, 1, 10, 10))
		}
		pages, err := Parse([]byte(file(cells.String())))
		require.NoError(t, err)
		assert.True(t, pages[0].TooLarge)

		page := drawn(t, `<object id="a" label="`+strings.Repeat("%big%", 100000)+`" placeholders="1" big="`+
			strings.Repeat("x", 1000000)+`"><mxCell vertex="1" parent="1"/></object>`)
		assert.Len(t, page.Data.Nodes[0].Text, thunderdome.DiagramTextMaxLength)
	})
}

func TestParseConnectors(t *testing.T) {
	ends := at("a", "1", "A", "", 0, 0, 80, 40) + at("b", "1", "B", "", 300, 0, 80, 40)
	edge := func(style string) thunderdome.DiagramEdge {
		page := drawn(t, ends+`<mxCell id="e" style="`+style+`" edge="1" parent="1" source="a" target="b"/>`)
		require.Len(t, page.Data.Edges, 1)

		return page.Data.Edges[0]
	}

	t.Run("arrowheads", func(t *testing.T) {
		for style, want := range map[string][3]string{
			"":                                {"end", "", ""},
			"endArrow=none;":                  {"none", "", ""},
			"startArrow=classic;":             {"both", "", ""},
			"startArrow=block;endArrow=none;": {"none", "arrow", ""},
			"endArrow=block;endFill=0;":       {"end", "", "triangle"},
			"endArrow=open;":                  {"end", "", "open"},
			"startArrow=diamondThin;startFill=1;endArrow=none;": {"none", "diamondFilled", ""},
			"startArrow=ERone;endArrow=ERzeroToMany;":           {"both", "one", "zeroOrMany"},
		} {
			e := edge(style)
			assert.Equal(t, want, [3]string{e.Arrows, e.StartHead, e.EndHead}, style)
		}
	})

	t.Run("sides and colors", func(t *testing.T) {
		e := edge("exitX=0.5;exitY=1;entryX=0;entryY=0.5;strokeColor=#b85450;fontSize=20;")

		assert.Equal(t, []string{"bottom", "left", "#b85450", "straight"}, []string{e.FromSide, e.ToSide, e.Color, e.Route})
		assert.Equal(t, 20, e.FontSize)
	})

	t.Run("a black label of a colored line stays the usual color, not the line's", func(t *testing.T) {
		assert.Equal(t, "default", edge("strokeColor=#b85450;").TextColor)
		assert.Equal(t, "default", edge("strokeColor=#b85450;fontColor=#000000;").TextColor)
		assert.Equal(t, "#00ff00", edge("strokeColor=#b85450;fontColor=#00FF00;").TextColor)
		assert.Empty(t, edge("fontColor=#000000;").TextColor)
	})

	t.Run("bends and labels of its own", func(t *testing.T) {
		var bends strings.Builder
		for i := range 30 {
			fmt.Fprintf(&bends, `<mxPoint x="%d" y="100"/>`, i*10)
		}
		page := drawn(t, ends+`<mxCell id="e" value="reads" edge="1" parent="1" source="a" target="b">`+
			`<mxGeometry relative="1" as="geometry"><Array as="points">`+bends.String()+`</Array></mxGeometry></mxCell>`+
			`<mxCell id="l" value="1..*" style="edgeLabel;" vertex="1" connectable="0" parent="e">`+
			`<mxGeometry x="0.8" relative="1" as="geometry"/></mxCell>`)

		require.Len(t, page.Data.Nodes, 2)
		e := page.Data.Edges[0]
		assert.Equal(t, "reads\n1..*", e.Text)
		require.Len(t, e.Points, thunderdome.DiagramMaxPoints)
		assert.Equal(t, thunderdome.DiagramPoint{X: 0, Y: 100}, e.Points[0])
		assert.Equal(t, thunderdome.DiagramPoint{X: 290, Y: 100}, e.Points[len(e.Points)-1])
		assert.Equal(t, []Skipped{{Bends, 1}}, page.Skipped)
	})

	t.Run("those that can't be drawn are counted", func(t *testing.T) {
		page := drawn(t, ends+`<mxCell id="e" edge="1" parent="1" source="a"/>`+
			`<mxCell id="f" edge="1" parent="1" source="b" target="b"/>`)

		assert.Empty(t, page.Data.Edges)
		assert.Equal(t, []Skipped{{Unjoined, 1}, {SelfLink, 1}}, page.Skipped)
	})
}

func TestParseHostileAndOdd(t *testing.T) {
	t.Run("cells sharing an ID, or without one, are read once or not at all", func(t *testing.T) {
		var cells strings.Builder
		cells.WriteString(at("t", "1", "T", "shape=table;", 0, 0, 100, 100))
		for range 7000 {
			cells.WriteString(at("r", "t", "row", "", 0, 0, 10, 10))
			cells.WriteString(at("x", "r", "x", "", 0, 0, 10, 10))
			cells.WriteString(at("", "r", "x", "", 0, 0, 10, 10))
		}
		started := time.Now()
		page := drawn(t, cells.String())

		require.Len(t, page.Data.Nodes, 1)
		assert.Equal(t, "T\nrow x", page.Data.Nodes[0].Text)
		assert.Less(t, time.Since(started), 5*time.Second)
	})

	t.Run("a picture from elsewhere is a picture, whatever its address says", func(t *testing.T) {
		page := drawn(t, vertex("a", "Me", "shape=image;image=https://example.com/user/photo.png;"))

		assert.Equal(t, "rectangle", page.Data.Nodes[0].Type)
		assert.Equal(t, []Skipped{{Image, 1}}, page.Skipped)
	})

	t.Run("cells of a table in a label are kept apart", func(t *testing.T) {
		page := drawn(t, vertex("a", "&lt;table&gt;&lt;tr&gt;&lt;td&gt;id&lt;/td&gt;&lt;td&gt;int&lt;/td&gt;&lt;/tr&gt;&lt;/table&gt;", "html=1;"))

		assert.Equal(t, "id int", page.Data.Nodes[0].Text)
	})

	t.Run("an arrowhead there is no like of is an arrow, and a connector into what is hidden says so", func(t *testing.T) {
		page := drawn(t, at("a", "1", "A", "", 0, 0, 80, 40)+at("c", "1", "Closed", "swimlane;", 200, 0, 120, 30, `collapsed="1"`)+
			at("d", "c", "Inside", "", 0, 0, 80, 40)+
			`<mxCell id="e" style="endArrow=oval;startArrow=cross;" edge="1" parent="1" source="a" target="c"/>`+
			`<mxCell id="f" edge="1" parent="1" source="a" target="d"/>`)

		require.Len(t, page.Data.Edges, 1)
		assert.Equal(t, "both", page.Data.Edges[0].Arrows)
		assert.Equal(t, []Skipped{{Hidden, 2}, {Arrowhead, 2}}, page.Skipped)
	})
}
