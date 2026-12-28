// Package drawio reads draw.io (diagrams.net) files and draws each of their pages as a diagram. It keeps what a diagram
// can show, and says what it left out or simplified. The file is never kept.
package drawio

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// MaxBytes is the largest file read
	MaxBytes = 5 << 20
	// MaxPages is the most pages a file can have
	MaxPages = 50
	// the most the pages of a file can inflate to, far more than the shapes a diagram holds take
	maxInflated = 20 << 20
)

var (
	// ErrUnreadable is returned for a file that isn't a draw.io file
	ErrUnreadable = errors.New("DRAWIO_UNREADABLE")
	// ErrTooLarge is returned for a file of too many bytes or pages
	ErrTooLarge = errors.New("DRAWIO_TOO_LARGE")
)

// Page is a page of a file, drawn as a diagram
type Page struct {
	Name string
	Data thunderdome.DiagramData
	// TooLarge is a page of more shapes or connectors than a diagram holds, which has no Data
	TooLarge bool
	// Skipped is what of the page isn't in the drawing, or isn't as it was
	Skipped []Skipped
}

type xmlFile struct {
	XMLName  xml.Name
	Diagrams []struct {
		Name  string    `xml:"name,attr"`
		Model *xmlModel `xml:"mxGraphModel"`
		// Packed is the model compressed, as draw.io saves it by default in some versions
		Packed string `xml:",chardata"`
	} `xml:"diagram"`
	// Root is that of a file that is one model without a file around it
	Root *xmlRoot `xml:"root"`
}

type xmlModel struct {
	Root xmlRoot `xml:"root"`
}

type xmlRoot struct {
	// Cells are mxCell elements, and the object and UserObject elements that wrap one to give it data
	Cells []xmlElement `xml:",any"`
}

type xmlElement struct {
	XMLName  xml.Name
	Attrs    []xml.Attr   `xml:",any,attr"`
	Cell     *xmlElement  `xml:"mxCell"`
	Geometry *xmlGeometry `xml:"mxGeometry"`
}

type xmlGeometry struct {
	X        float64    `xml:"x,attr"`
	Y        float64    `xml:"y,attr"`
	Width    float64    `xml:"width,attr"`
	Height   float64    `xml:"height,attr"`
	Relative bool       `xml:"relative,attr"`
	Points   []xmlPoint `xml:"mxPoint"`
	Arrays   []struct {
		As     string     `xml:"as,attr"`
		Points []xmlPoint `xml:"mxPoint"`
	} `xml:"Array"`
}

type xmlPoint struct {
	X  float64 `xml:"x,attr"`
	Y  float64 `xml:"y,attr"`
	As string  `xml:"as,attr"`
}

// Parse reads a file, drawing each of its pages
func Parse(file []byte) ([]Page, error) {
	if len(file) > MaxBytes {
		return nil, ErrTooLarge
	}
	var doc xmlFile
	if err := xml.Unmarshal(file, &doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadable, err)
	}

	switch doc.XMLName.Local {
	case "mxGraphModel":
		if doc.Root == nil {
			return nil, ErrUnreadable
		}

		return []Page{draw("", *doc.Root)}, nil
	case "mxfile":
	default:
		return nil, ErrUnreadable
	}

	if len(doc.Diagrams) == 0 {
		return nil, ErrUnreadable
	}
	if len(doc.Diagrams) > MaxPages {
		return nil, ErrTooLarge
	}
	pages := make([]Page, 0, len(doc.Diagrams))
	room := maxInflated
	for _, d := range doc.Diagrams {
		model := d.Model
		if model == nil && strings.TrimSpace(d.Packed) != "" {
			unpacked, err := unpack(d.Packed, room)
			if err != nil {
				return nil, err
			}
			room -= len(unpacked)
			model = &xmlModel{}
			if err := xml.Unmarshal(unpacked, model); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrUnreadable, err)
			}
		}
		if model == nil {
			model = &xmlModel{}
		}
		pages = append(pages, draw(d.Name, model.Root))
	}

	return pages, nil
}

// unpack reads a page saved compressed: the model URL encoded, deflated and written as base64
func unpack(packed string, room int) ([]byte, error) {
	deflated, err := base64.StdEncoding.DecodeString(strings.TrimSpace(packed))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadable, err)
	}
	inflated, err := io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(deflated)), int64(room)+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadable, err)
	}
	if len(inflated) > room {
		return nil, ErrTooLarge
	}
	model, err := url.PathUnescape(string(inflated))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadable, err)
	}

	return []byte(model), nil
}
