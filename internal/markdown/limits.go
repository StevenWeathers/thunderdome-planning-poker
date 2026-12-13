package markdown

import (
	"bytes"
	"errors"
)

// ErrTooComplex is returned for Markdown that would take far more time or memory to render than its size suggests
var ErrTooComplex = errors.New("markdown is too complex to render")

// The parser's work on some shapes grows with the square of their size, so a page within its size limit could hold a
// processor for minutes, or render to gigabytes. These are far more than a page someone wrote needs.
const (
	// the parser reads the rest of the line for each link's address
	maxLinkWork = 200_000_000
	// and matches each emphasis marker against the others of its paragraph
	maxEmphasisWork = 400_000_000
	// every link reference definition is checked against the ones before it
	maxReferences = 10_000
	// a row is filled out to as many cells as its table has columns
	maxTableCells = 100_000
	// quotes and lists within each other on one line
	maxNesting = 100
	// repeated footnotes and tasks render to many times their source
	maxRendered = 4 << 20
)

// check refuses source the parser would be slow with. It errs towards counting too much, as in code, which is cheap.
func check(source []byte) error {
	var linkWork, emphasisWork, references, cells int
	// of the paragraph and table being read
	var markers, columns int

	for line := range bytes.Lines(source) {
		linkWork += bytes.Count(line, []byte("](")) * len(line)
		references += bytes.Count(line, []byte("]:"))

		content := bytes.TrimSpace(line)
		if len(content) == 0 {
			emphasisWork += markers * markers
			markers, columns = 0, 0
			continue
		}
		markers += runs(content, "*_~")

		if nesting(content) > maxNesting {
			return ErrTooComplex
		}
		if columns > 0 {
			cells += columns
		} else if delimiterRow(content) {
			columns = bytes.Count(content, []byte("|")) + 1
			cells += columns
		}
		if linkWork > maxLinkWork || cells > maxTableCells {
			return ErrTooComplex
		}
	}
	emphasisWork += markers * markers
	if emphasisWork > maxEmphasisWork || references > maxReferences {
		return ErrTooComplex
	}

	return nil
}

// runs counts the runs of any of the characters
func runs(line []byte, characters string) int {
	count, last := 0, byte(0)
	for _, c := range line {
		if c != last && bytes.IndexByte([]byte(characters), c) >= 0 {
			count++
		}
		last = c
	}

	return count
}

// nesting is how many quotes and list items a line starts within one another
func nesting(line []byte) int {
	depth := 0
	for i, c := range line {
		switch {
		case c == '>':
			depth++
		case c == ' ' || c == '\t' || c == '.' || c == ')' || (c >= '0' && c <= '9'):
		case (c == '-' || c == '*' || c == '+') && i+1 < len(line) && (line[i+1] == ' ' || line[i+1] == '\t'):
			depth++
		default:
			return depth
		}
	}

	return depth
}

// delimiterRow tells whether a line could be the one under a table's headings, perhaps in a quote
func delimiterRow(line []byte) bool {
	return bytes.Contains(line, []byte("-")) && bytes.Contains(line, []byte("|")) &&
		len(bytes.Trim(line, "|-: \t>")) == 0
}
