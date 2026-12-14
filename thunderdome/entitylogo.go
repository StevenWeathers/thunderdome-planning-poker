package thunderdome

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"slices"

	"github.com/anthonynsimon/bild/transform"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/saferimg"
)

const (
	// EntityLogoMaxBytes is the largest file that can be uploaded as a logo
	EntityLogoMaxBytes = 2 << 20
	// EntityLogoSize is the width and height, in pixels, a logo is at most stored at
	EntityLogoSize = 256
	// EntityLogoMaxDimension is the widest or tallest an uploaded logo may be, in pixels
	EntityLogoMaxDimension = 8000
	// EntityLogoMaxMemory is the most memory an uploaded logo may need once decoded, which is about 16 million pixels
	EntityLogoMaxMemory = 64 << 20
)

// ErrLogoNotFound is returned when the project, team, organization or department has no logo
var ErrLogoNotFound = errors.New("LOGO_NOT_FOUND")

// EntityLogoKind is what a logo belongs to
type EntityLogoKind string

// the things that can have a logo
const (
	EntityLogoProject      EntityLogoKind = "project"
	EntityLogoTeam         EntityLogoKind = "team"
	EntityLogoOrganization EntityLogoKind = "organization"
	EntityLogoDepartment   EntityLogoKind = "department"
)

// entityLogoFormats are the pictures that can be uploaded. SVG is left out as it can carry scripts.
var entityLogoFormats = []string{"png", "jpeg", "gif", "webp"}

// EntityLogo is the logo of a project, team, organization or department
type EntityLogo struct {
	ContentType string
	Data        []byte
}

// NewEntityLogo checks an uploaded file, whose bytes alone decide its type, and makes the logo from it. The whole of
// the picture is kept: scaled down to fit EntityLogoSize pixels, and centered on a transparent square so that a wide
// or tall one isn't cut off. It is kept as a PNG, so nothing else of the file is, which leaves out where a photo was
// taken and all but the first frame of an animation. A small picture isn't made larger, which would only blur it.
func NewEntityLogo(data []byte) (EntityLogo, error) {
	var logo EntityLogo
	if len(data) > EntityLogoMaxBytes {
		return logo, ErrImageTooLarge
	}

	config, format, _, err := saferimg.PeekConfig(bytes.NewReader(data))
	if err != nil || !slices.Contains(entityLogoFormats, format) {
		return logo, ErrImageInvalid
	}

	err = saferimg.ShouldDecode(saferimg.Opts{
		MaxWidth:  EntityLogoMaxDimension,
		MaxHeight: EntityLogoMaxDimension,
		MaxMemory: EntityLogoMaxMemory,
	}, config)
	if errors.Is(err, saferimg.ErrInvalidDimension) {
		return logo, ErrImageInvalid
	}
	if err != nil {
		return logo, ErrImageDimensions
	}

	picture, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return logo, ErrImageInvalid
	}

	bounds := picture.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return logo, ErrImageInvalid
	}
	if longest := max(width, height); longest > EntityLogoSize {
		width = max(1, width*EntityLogoSize/longest)
		height = max(1, height*EntityLogoSize/longest)
		picture = transform.Resize(picture, width, height, transform.Linear)
	}

	side := max(width, height)
	canvas := image.NewNRGBA(image.Rect(0, 0, side, side))
	origin := image.Pt((side-width)/2, (side-height)/2)
	draw.Draw(canvas, image.Rectangle{Min: origin, Max: origin.Add(image.Pt(width, height))}, picture,
		picture.Bounds().Min, draw.Over)

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, canvas); err != nil {
		return logo, ErrImageInvalid
	}

	return EntityLogo{ContentType: "image/png", Data: encoded.Bytes()}, nil
}
