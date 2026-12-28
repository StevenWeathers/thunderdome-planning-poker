package drawio

import (
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// style is a cell's: names of styles, and values by key, written as "ellipse;fillColor=#fff;"
type style struct {
	names  []string
	values map[string]string
}

func readStyle(text string) style {
	s := style{values: map[string]string{}}
	for part := range strings.SplitSeq(text, ";") {
		key, value, has := strings.Cut(strings.TrimSpace(part), "=")
		switch {
		case has:
			s.values[key] = value
		case key != "":
			s.names = append(s.names, key)
		}
	}

	return s
}

func (s style) on(key string) bool { return s.values[key] == "1" }

// is whether the style or the shape it names is one of those
func (s style) is(names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool {
		return s.values["shape"] == name || slices.Contains(s.names, name)
	})
}

// the words of a stencil's or icon's name that say what it is of, the first that is found deciding
var icons = []struct {
	kind  string
	words []string
}{
	{"loadbalancer", []string{"balancer", "balancing", "loadbalancer", "elb", "alb", "nlb"}},
	{"gateway", []string{"gateway"}},
	{"firewall", []string{"firewall", "waf"}},
	{"cache", []string{"cache", "elasticache", "redis", "memcached"}},
	{"database", []string{"database", "databases", "rds", "dynamodb", "aurora", "sql", "redshift", "cosmos"}},
	{"queue", []string{"queue", "sqs", "sns", "kafka", "kinesis", "pubsub"}},
	{"storage", []string{"storage", "s3", "bucket", "blob", "efs", "glacier"}},
	{"function", []string{"lambda", "function", "functions"}},
	{"container", []string{"container", "containers", "docker", "kubernetes", "ecs", "eks", "fargate"}},
	{"server", []string{"server", "servers", "ec2", "instance", "machine"}},
	{"browser", []string{"browser"}},
	{"mobile", []string{"mobile", "phone", "iphone", "android", "smartphone"}},
	{"user", []string{"user", "users", "person", "actor"}},
	{"document", []string{"document"}},
	{"cloud", []string{"cloud"}},
}

// icon is what a stencil or an icon draw.io ships is of, empty when it can't be told
func (s style) icon() string {
	var names []string
	if shape, found := strings.CutPrefix(s.values["shape"], "mxgraph."); found {
		names = append(names, shape)
	}
	names = append(names, s.values["resIcon"], s.values["prIcon"])
	// only the pictures draw.io ships are named for what they are of
	if image := s.values["image"]; strings.HasPrefix(image, "img/lib/") {
		names = append(names, strings.TrimSuffix(image, path.Ext(image)))
	}
	words := strings.FieldsFunc(strings.ToLower(strings.Join(names, " ")), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	// the folders of a library name its subject, so the last words are tried first
	for _, word := range slices.Backward(words) {
		for _, icon := range icons {
			if slices.Contains(icon.words, word) {
				return icon.kind
			}
		}
	}

	return ""
}

// kind is the type of shape a cell is drawn as, saying what couldn't be, and whether it is an icon that draw.io draws
// with its label beside it
func (p *page) kind(c *cell) (string, bool) {
	s := c.style
	switch {
	case s.is("note"):
		return "note", false
	case s.is("cylinder", "cylinder3", "datastore", "mxgraph.flowchart.database"):
		return "database", false
	case s.is("cloud", "mxgraph.basic.cloud_rect"):
		return "cloud", false
	case s.is("document", "mxgraph.flowchart.document"):
		return "document", false
	case s.is("umlActor", "actor"):
		return "user", true
	}
	if icon := s.icon(); icon != "" {
		return icon, true
	}
	switch {
	case s.values["image"] != "":
		p.skip(Image)
		return "rectangle", false
	case s.is("ellipse", "doubleEllipse", "mxgraph.flowchart.start_2"):
		return "ellipse", false
	case s.is("rhombus", "mxgraph.flowchart.decision"):
		return "diamond", false
	case s.is("text"):
		return "text", false
	case !slices.Contains([]string{"", "rectangle", "process", "partialRectangle", "label"}, s.values["shape"]),
		s.is("triangle", "hexagon"):
		p.skip(Shape)
	}
	if s.on("rounded") {
		return "rounded", false
	}

	return "rectangle", false
}

// color is the nearest named color to one written as #rrggbb, "default" for white, black and what can't be read
func color(hex string) string {
	digits, found := strings.CutPrefix(hex, "#")
	value, err := strconv.ParseUint(digits, 16, 32)
	if !found || len(digits) != 6 || err != nil {
		return "default"
	}
	r, g, b := float64(value>>16)/255, float64(value>>8&0xff)/255, float64(value&0xff)/255
	high, low := max(r, g, b), min(r, g, b)
	light := (high + low) / 2
	if light > 0.97 || light < 0.12 {
		return "default"
	}
	spread := high - low
	if spread/(1-math.Abs(2*light-1)) < 0.15 {
		return "gray"
	}
	var hue float64
	switch high {
	case r:
		hue = math.Mod((g-b)/spread+6, 6)
	case g:
		hue = (b-r)/spread + 2
	default:
		hue = (r-g)/spread + 4
	}
	hue *= 60
	for _, band := range []struct {
		below float64
		color string
	}{
		{15, "red"}, {42, "orange"}, {70, "yellow"}, {160, "green"}, {195, "teal"}, {230, "blue"}, {255, "indigo"},
		{300, "purple"}, {345, "pink"},
	} {
		if hue < band.below {
			return band.color
		}
	}

	return "red"
}

// exact is a color written as #rrggbb, empty for none and what can't be read
func exact(value string) string {
	digits, found := strings.CutPrefix(value, "#")
	if _, err := strconv.ParseUint(digits, 16, 32); !found || len(digits) != 6 || err != nil {
		return ""
	}

	return strings.ToLower(value)
}

// paint is a shape's fill and border as they were. draw.io's usual white and black are left to follow the theme.
func paint(s style) (string, string) {
	fill, stroke := exact(s.values["fillColor"]), exact(s.values["strokeColor"])
	if fill == "" || fill == "#ffffff" {
		if stroke == "#000000" {
			stroke = ""
		}

		return "default", stroke
	}
	switch {
	case s.values["strokeColor"] == "none":
		stroke = fill
	case stroke == "":
		stroke = "#000000"
	}

	return fill, stroke
}

// ink is a color of text or a line, left out when it is the usual black, which on a fill of its own is kept
func ink(value string, filled bool) string {
	if found := exact(value); found != "#000000" || filled {
		return found
	}

	return ""
}

// fontSize is the size of a label, left out when it is draw.io's usual one
func fontSize(s style) int {
	size, err := strconv.ParseFloat(s.values["fontSize"], 64)
	if err != nil || size == 12 || math.IsNaN(size) {
		return 0
	}

	return int(math.Max(thunderdome.DiagramMinFontSize, math.Min(thunderdome.DiagramMaxFontSize, math.Round(size))))
}
