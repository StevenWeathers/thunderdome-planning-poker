package drawio

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The reasons something was left out or simplified
const (
	// Shape is a shape there is no like of, drawn as a rectangle
	Shape = "shape"
	// Image is a picture, which isn't carried over
	Image = "image"
	// Unjoined is a connector without a shape at both ends
	Unjoined = "unjoined"
	// SelfLink is a connector from a shape to itself, which can't be drawn
	SelfLink = "self_link"
	// Hidden is what was on a hidden layer or in a collapsed shape
	Hidden = "hidden"
	// Link is a link to a page or an address
	Link = "link"
	// Rotation is a shape that was turned, drawn upright
	Rotation = "rotation"
	// Bends is a connector with more bends than are kept
	Bends = "bends"
	// Arrowhead is an end of a connector there is no like of, drawn as an arrow
	Arrowhead = "arrowhead"
	// Truncated is text longer than a shape or connector holds
	Truncated = "truncated"
)

// Skipped is how much of a page was left out or simplified for a reason
type Skipped struct {
	// Reason is shape, image, unjoined, self_link, hidden, link, rotation, bends, arrowhead or truncated
	Reason string `json:"reason"`
	Count  int    `json:"count"`
}

const (
	// the least room of a shape made of an icon
	iconWidth, iconHeight = 160, 80
	// how far up the cells around a cell are followed, which is far deeper than anyone draws
	maxDepth = 32
)

// cell is an mxCell, with what an element around it says of it
type cell struct {
	id, parent, source, target string
	value                      string
	style                      style
	vertex, edge               bool
	invisible, collapsed, link bool
	// data are the attributes of the element around the cell
	data     map[string]string
	geometry xmlGeometry
	// index tells the cell from the others, shorter than its ID may be
	index int
}

func attributes(e xmlElement) map[string]string {
	found := make(map[string]string, len(e.Attrs))
	for _, a := range e.Attrs {
		found[a.Name.Local] = a.Value
	}

	return found
}

func readCell(e xmlElement) (cell, bool) {
	outer := attributes(e)
	c := cell{id: outer["id"]}
	inner, shape := outer, e.Geometry
	switch e.XMLName.Local {
	case "mxCell":
		c.value = outer["value"]
	case "object", "UserObject":
		if e.Cell == nil {
			return c, false
		}
		inner, shape = attributes(*e.Cell), e.Cell.Geometry
		c.value, c.data, c.link = outer["label"], outer, outer["link"] != ""
	default:
		return c, false
	}
	c.parent, c.source, c.target = inner["parent"], inner["source"], inner["target"]
	c.style = readStyle(inner["style"])
	c.vertex, c.edge = inner["vertex"] == "1", inner["edge"] == "1"
	c.invisible, c.collapsed = inner["visible"] == "0", inner["collapsed"] == "1"
	if shape != nil {
		c.geometry = *shape
	}

	return c, true
}

type page struct {
	cells    []cell
	byID     map[string]*cell
	children map[string][]*cell
	// ends are the cells that connectors start or end at
	ends map[string]bool
	// drawn are the shapes by the cell each stands for, a cell that is part of another giving that one's
	drawn map[string]int
	// part are the cells drawn as part of another, such as the rows of a table
	part    map[string]bool
	data    thunderdome.DiagramData
	skipped map[string]int
	order   []string
}

func (p *page) skip(reason string) {
	if p.skipped[reason] == 0 {
		p.order = append(p.order, reason)
	}
	p.skipped[reason]++
}

// fit cuts text to a length, saying that it did
func (p *page) fit(text string, most int) string {
	runes := []rune(text)
	if len(runes) <= most {
		return text
	}
	p.skip(Truncated)

	return string(runes[:most])
}

// around are the cells a cell is inside, the nearest first
func (p *page) around(c *cell) []*cell {
	var found []*cell
	for at := p.byID[c.parent]; at != nil && len(found) < maxDepth; at = p.byID[at.parent] {
		found = append(found, at)
	}

	return found
}

// hidden is whether the cell is on a hidden layer or inside something hidden or collapsed
func (p *page) hidden(c *cell) bool {
	return c.invisible || slices.ContainsFunc(p.around(c), func(at *cell) bool { return at.invisible || at.collapsed })
}

// origin is where the positions inside a cell's parent are measured from
func (p *page) origin(c *cell) (x float64, y float64) {
	for _, at := range p.around(c) {
		if at.vertex {
			x, y = x+at.geometry.X, y+at.geometry.Y
		}
	}

	return x, y
}

// coordinate keeps a position on a canvas that can be drawn
func coordinate(value float64) float64 {
	const most = 100000
	if math.IsNaN(value) {
		return 0
	}

	return math.Round(math.Max(-most, math.Min(most, value))*100) / 100
}

func side(value float64) float64 { return math.Max(1, coordinate(value)) }

// edgeLabel is a cell holding more of a connector's label
func (p *page) edgeLabel(c *cell) bool {
	parent := p.byID[c.parent]

	return c.vertex && parent != nil && parent.edge
}

// shapesIn are the shapes directly inside a cell
func (p *page) shapesIn(c *cell) []*cell {
	var found []*cell
	for _, child := range p.children[c.id] {
		if child.vertex && !child.invisible {
			found = append(found, child)
		}
	}

	return found
}

// rows are the shapes in a cell from the top
func (p *page) rows(c *cell) []*cell {
	rows := p.shapesIn(c)
	slices.SortStableFunc(rows, func(a, b *cell) int { return cmp.Compare(a.geometry.Y, b.geometry.Y) })

	return rows
}

// compartments is whether a cell is a class, or the like, whose children are the lines of its text
func (p *page) compartments(c *cell) bool {
	children := p.shapesIn(c)

	return c.style.values["childLayout"] == "stackLayout" && len(children) > 0 &&
		!slices.ContainsFunc(children, func(child *cell) bool {
			return !child.style.is("text", "line") || len(p.children[child.id]) > 0
		})
}

// marks of keys, which a column's line ends with
func isMark(text string) bool {
	for mark := range strings.SplitSeq(text, ",") {
		switch strings.TrimRight(strings.TrimSpace(mark), "0123456789") {
		case "PK", "FK", "UQ", "NN":
		default:
			return false
		}
	}

	return true
}

// tableText is a table's name and a line for each of its rows, which then are part of it
func (p *page) tableText(c *cell) string {
	lines := []string{strings.ReplaceAll(plain(c, c.value), "\n", " ")}
	length := len(lines[0])
	for _, row := range p.rows(c) {
		var words, marks []string
		add := func(at *cell) {
			p.part[at.id] = true
			text := strings.Join(strings.Fields(plain(at, at.value)), " ")
			switch {
			case text == "":
			case isMark(text):
				for mark := range strings.SplitSeq(text, ",") {
					marks = append(marks, strings.TrimSpace(mark))
				}
			default:
				words = append(words, text)
			}
		}
		add(row)
		cells := p.shapesIn(row)
		slices.SortStableFunc(cells, func(a, b *cell) int { return cmp.Compare(a.geometry.X, b.geometry.X) })
		for _, each := range cells {
			add(each)
		}
		// past what a shape holds the rows are only marked as part of it
		if line := strings.Join(append(words, marks...), " "); line != "" && length <= 4*thunderdome.DiagramTextMaxLength {
			lines, length = append(lines, line), length+len(line)
		}
	}

	return strings.Join(lines, "\n")
}

// c4 is the type of a C4 element, empty for other cells
func c4(c *cell) string {
	kind := strings.ToLower(c.data["c4Type"])
	if kind == "" {
		return ""
	}
	queued := c.style.values["direction"] == "south"
	switch {
	case strings.Contains(kind, "boundary"):
		return "c4Boundary"
	case strings.Contains(kind, "person"):
		return "c4Person"
	case c.style.is("cylinder", "cylinder3") && queued:
		return "c4Queue"
	case c.style.is("cylinder", "cylinder3"):
		return "c4Database"
	case strings.Contains(kind, "system"):
		// draw.io tells those outside apart only by being gray
		if strings.Contains(kind, "external") || color(c.style.values["fillColor"]) == "gray" {
			return "c4External"
		}
		return "c4System"
	case strings.Contains(kind, "container"):
		return "c4Container"
	case strings.Contains(kind, "component"):
		return "c4Component"
	}

	return ""
}

// swimlaneKind is the type of a swimlane, empty for other cells
func swimlaneKind(c *cell) string {
	switch {
	case c.style.is("swimlane") && c.style.values["horizontal"] == "0":
		return "lane"
	case c.style.is("swimlane"):
		return "swimlane"
	}

	return ""
}

func (p *page) vertex(c *cell) {
	x, y := p.origin(c)
	w, h := c.geometry.Width, c.geometry.Height
	if parent := p.byID[c.parent]; c.geometry.Relative && parent != nil {
		x, y = x+c.geometry.X*parent.geometry.Width, y+c.geometry.Y*parent.geometry.Height
		for _, offset := range c.geometry.Points {
			if offset.As == "offset" {
				x, y = x+offset.X, y+offset.Y
			}
		}
	} else {
		x, y = x+c.geometry.X, y+c.geometry.Y
	}
	if w <= 0 {
		w = 120
	}
	if h <= 0 {
		h = 60
	}

	node := thunderdome.DiagramNode{Color: "default"}
	var icon bool
	var text string
	switch kind := c4(c); {
	case kind != "":
		node.Type, text = kind, c.data["c4Name"]
		node.Tech = p.fit(cmp.Or(c.data["c4Technology"], c.data["c4Application"]), thunderdome.DiagramNameMaxLength)
		node.Caption = p.fit(c.data["c4Description"], thunderdome.DiagramNameMaxLength)
	case c.style.is("table") || p.compartments(c):
		node.Type, text = "table", p.tableText(c)
	default:
		text = plain(c, c.value)
		switch {
		case swimlaneKind(c) != "":
			node.Type = swimlaneKind(c)
		case len(p.shapesIn(c)) > 0 || c.style.is("group"):
			node.Type = "group"
		default:
			node.Type, icon = p.kind(c)
		}
	}
	// an icon is small, its label beside it, and a shape holds its label
	if icon {
		grownW, grownH := math.Max(w, iconWidth), math.Max(h, iconHeight)
		x, y, w, h = x-(grownW-w)/2, y-(grownH-h)/2, grownW, grownH
	}
	node.X, node.Y, node.W, node.H = coordinate(x), coordinate(y), side(w), side(h)
	node.Text = p.fit(text, thunderdome.DiagramTextMaxLength)
	// a C4 element's colors say what it is, as its type does here
	if !strings.HasPrefix(node.Type, "c4") {
		node.Color, node.StrokeColor = paint(c.style)
		node.TextColor = ink(c.style.values["fontColor"], node.Color != "default")
	}
	node.FontSize = fontSize(c.style)
	if turned, _ := strconv.ParseFloat(c.style.values["rotation"], 64); turned != 0 {
		p.skip(Rotation)
	}
	if c.link {
		p.skip(Link)
	}
	// the outermost group of shapes holds them all together
	for _, at := range slices.Backward(p.around(c)) {
		if p.onlyGroups(at) {
			node.Group = "g" + strconv.Itoa(at.index)
			break
		}
	}

	node.ID = "d" + strconv.Itoa(len(p.data.Nodes)+1)
	p.drawn[c.id] = len(p.data.Nodes)
	p.data.Nodes = append(p.data.Nodes, node)
}

// onlyGroups is a group that isn't itself drawn
func (p *page) onlyGroups(c *cell) bool { return c.vertex && c.style.is("group") && !p.ends[c.id] }

// end is the shape a connector meets at a cell, which may be part of another
func (p *page) end(id string) (int, bool) {
	c := p.byID[id]
	if c == nil {
		return 0, false
	}
	if at, ok := p.drawn[id]; ok {
		return at, true
	}
	if !p.part[id] {
		return 0, false
	}
	for _, above := range p.around(c) {
		if at, ok := p.drawn[above.id]; ok {
			return at, true
		}
	}

	return 0, false
}

// intoHidden is whether a connector ends on something that is hidden
func (p *page) intoHidden(id string) bool {
	c := p.byID[id]

	return c != nil && p.hidden(c)
}

// drawable is whether there is a head like the one an end names
func drawable(name string) bool {
	return head(name, "") != "arrow" || slices.Contains([]string{"classic", "classicThin", "block", "blockThin"}, name)
}

// head is what a connector's end is drawn with
func head(name string, fill string) string {
	switch name {
	case "none":
		return "none"
	case "classic", "classicThin", "block", "blockThin":
		if fill == "0" {
			return "triangle"
		}
	case "open", "openThin", "async", "openAsync":
		return "open"
	case "diamond", "diamondThin":
		if fill == "0" {
			return "diamond"
		}
		return "diamondFilled"
	case "ERone", "ERmandOne":
		return "one"
	case "ERmany":
		return "many"
	case "ERoneToMany":
		return "oneOrMany"
	case "ERzeroToOne":
		return "zeroOrOne"
	case "ERzeroToMany":
		return "zeroOrMany"
	}

	return "arrow"
}

// sideAt is the side of a shape a connector is fixed to, by where on it draw.io has it
func sideAt(x string, y string) string {
	across, errX := strconv.ParseFloat(x, 64)
	down, errY := strconv.ParseFloat(y, 64)
	switch {
	case errX != nil || errY != nil:
		return ""
	case down == 0 && across > 0 && across < 1:
		return "top"
	case down == 1 && across > 0 && across < 1:
		return "bottom"
	case across == 0:
		return "left"
	case across == 1:
		return "right"
	}

	return ""
}

// bends are the points a connector is bent through, keeping as many as it can have spread along it
func (p *page) bends(c *cell) []thunderdome.DiagramPoint {
	x, y := p.origin(c)
	var points []thunderdome.DiagramPoint
	for _, array := range c.geometry.Arrays {
		if array.As != "points" {
			continue
		}
		for _, point := range array.Points {
			points = append(points, thunderdome.DiagramPoint{X: coordinate(x + point.X), Y: coordinate(y + point.Y)})
		}
	}
	if len(points) <= thunderdome.DiagramMaxPoints {
		return points
	}
	p.skip(Bends)
	kept := make([]thunderdome.DiagramPoint, thunderdome.DiagramMaxPoints)
	for i := range kept {
		kept[i] = points[i*(len(points)-1)/(len(kept)-1)]
	}

	return kept
}

func (p *page) connector(c *cell) {
	from, fromOK := p.end(c.source)
	to, toOK := p.end(c.target)
	switch {
	case p.intoHidden(c.source) || p.intoHidden(c.target):
		p.skip(Hidden)
		return
	case !fromOK || !toOK:
		p.skip(Unjoined)
		return
	case from == to:
		p.skip(SelfLink)
		return
	}

	var label []string
	length := 0
	add := func(text string) {
		if text != "" && length <= 4*thunderdome.DiagramTextMaxLength {
			label, length = append(label, text), length+len(text)
		}
	}
	var tech string
	if strings.EqualFold(c.data["c4Type"], "relationship") {
		add(c.data["c4Description"])
		tech = c.data["c4Technology"]
	} else {
		add(plain(c, c.value))
	}
	for _, child := range p.shapesIn(c) {
		add(plain(child, child.value))
	}

	edge := thunderdome.DiagramEdge{
		ID: "e" + strconv.Itoa(len(p.data.Edges)+1), From: p.data.Nodes[from].ID, To: p.data.Nodes[to].ID,
		Text:  p.fit(strings.Join(label, "\n"), thunderdome.DiagramTextMaxLength),
		Tech:  p.fit(tech, thunderdome.DiagramNameMaxLength),
		Route: "straight", Arrows: "none", Dashed: c.style.on("dashed"),
		Color: ink(c.style.values["strokeColor"], false), TextColor: ink(c.style.values["fontColor"], false),
		FontSize: fontSize(c.style),
		FromSide: sideAt(c.style.values["exitX"], c.style.values["exitY"]),
		ToSide:   sideAt(c.style.values["entryX"], c.style.values["entryY"]),
		Points:   p.bends(c),
	}
	// a label without a color takes the line's, where draw.io's is black
	if edge.Color != "" && edge.TextColor == "" {
		edge.TextColor = "default"
	}
	if strings.Contains(c.style.values["edgeStyle"], "EdgeStyle") {
		edge.Route = "elbow"
	}

	// draw.io puts an arrow on the end unless told otherwise
	for _, name := range []string{c.style.values["startArrow"], c.style.values["endArrow"]} {
		if name != "" && !drawable(name) {
			p.skip(Arrowhead)
		}
	}
	start := head(cmp.Or(c.style.values["startArrow"], "none"), c.style.values["startFill"])
	end := head(cmp.Or(c.style.values["endArrow"], "classic"), c.style.values["endFill"])
	switch {
	case start != "none" && end != "none":
		edge.Arrows = "both"
	case end != "none":
		edge.Arrows = "end"
	}
	// arrows can't say that only the start has one
	if start != "none" && (start != "arrow" || end == "none") {
		edge.StartHead = start
	}
	if end != "none" && end != "arrow" {
		edge.EndHead = end
	}
	p.data.Edges = append(p.data.Edges, edge)
}

func (p *page) full() bool {
	return len(p.data.Nodes) > thunderdome.DiagramMaxNodes || len(p.data.Edges) > thunderdome.DiagramMaxEdges
}

func draw(name string, root xmlRoot) Page {
	p := &page{
		byID: map[string]*cell{}, children: map[string][]*cell{}, ends: map[string]bool{},
		drawn: map[string]int{}, part: map[string]bool{}, skipped: map[string]int{},
		data: thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{}, Edges: []thunderdome.DiagramEdge{}},
	}
	seen := map[string]bool{}
	for _, element := range root.Cells {
		if c, ok := readCell(element); ok && c.id != "" && !seen[c.id] {
			seen[c.id] = true
			p.cells = append(p.cells, c)
		}
	}
	for i := range p.cells {
		c := &p.cells[i]
		p.byID[c.id] = c
		c.index = i
		p.children[c.parent] = append(p.children[c.parent], c)
		if c.edge {
			p.ends[c.source], p.ends[c.target] = true, true
		}
	}

	for i := range p.cells {
		c := &p.cells[i]
		switch {
		case !c.vertex && !c.edge, p.part[c.id], p.edgeLabel(c):
		case p.hidden(c):
			p.skip(Hidden)
		case c.vertex && !p.onlyGroups(c):
			p.vertex(c)
		}
		if p.full() {
			break
		}
	}
	for i := range p.cells {
		if c := &p.cells[i]; c.edge && !p.full() && !p.hidden(c) {
			p.connector(c)
		}
	}

	result := Page{Name: name, Data: p.data, Skipped: []Skipped{}}
	for _, reason := range p.order {
		result.Skipped = append(result.Skipped, Skipped{Reason: reason, Count: p.skipped[reason]})
	}
	if p.full() {
		result.TooLarge, result.Data = true, thunderdome.DiagramData{}
	}

	return result
}
