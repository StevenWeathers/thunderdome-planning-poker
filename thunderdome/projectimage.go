package thunderdome

import (
	"bytes"
	"errors"
	"slices"

	// the formats that can be uploaded, registered for reading their headers
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/saferimg"
)

const (
	// ProjectImageMaxBytes is the largest image file that can be uploaded to a project
	ProjectImageMaxBytes = 5 << 20
	// ProjectImagesMaxTotalBytes is the most a project's images may take up together
	ProjectImagesMaxTotalBytes = 200 << 20
	// ProjectImagesMaxFreeBytes is that limit for a project without a subscription, where the instance requires one
	ProjectImagesMaxFreeBytes = 100 << 20
	// ProjectImageMaxDimension is the widest or tallest an image may be, in pixels
	ProjectImageMaxDimension = 20000
	// ProjectImageMaxMemory is the most memory a decoded image may need. A small file can declare a huge image, which
	// everyone viewing it would have to decode. This allows about 33 million pixels, the editor scales images wider
	// than 4K down before uploading them.
	ProjectImageMaxMemory = 128 << 20
)

// projectImageFormats are the accepted formats. SVG is left out as it can carry scripts.
var projectImageFormats = []string{"png", "jpeg", "gif", "webp"}

var (
	// ErrImageNotFound is returned when the project has no such image
	ErrImageNotFound = errors.New("IMAGE_NOT_FOUND")
	// ErrImageInvalid is returned when an upload isn't one of the accepted image formats
	ErrImageInvalid = errors.New("IMAGE_INVALID")
	// ErrImageTooLarge is returned when an image file is larger than ProjectImageMaxBytes
	ErrImageTooLarge = errors.New("IMAGE_TOO_LARGE")
	// ErrImageDimensions is returned when an image has too many pixels
	ErrImageDimensions = errors.New("IMAGE_DIMENSIONS_TOO_LARGE")
	// ErrImageQuotaReached is returned when a project's images would exceed its limit
	ErrImageQuotaReached = errors.New("IMAGE_QUOTA_REACHED")
)

// ProjectImage is an image uploaded to a project
type ProjectImage struct {
	ContentType string
	Data        []byte
}

// NewProjectImage checks an uploaded file, whose bytes alone decide its type
func NewProjectImage(data []byte) (ProjectImage, error) {
	var image ProjectImage
	if len(data) > ProjectImageMaxBytes {
		return image, ErrImageTooLarge
	}

	config, format, _, err := saferimg.PeekConfig(bytes.NewReader(data))
	if err != nil || !slices.Contains(projectImageFormats, format) {
		return image, ErrImageInvalid
	}

	err = saferimg.ShouldDecode(saferimg.Opts{
		MaxWidth:  ProjectImageMaxDimension,
		MaxHeight: ProjectImageMaxDimension,
		MaxMemory: ProjectImageMaxMemory,
	}, config)
	if errors.Is(err, saferimg.ErrInvalidDimension) {
		return image, ErrImageInvalid
	}
	if err != nil {
		return image, ErrImageDimensions
	}

	return ProjectImage{ContentType: "image/" + format, Data: data}, nil
}
