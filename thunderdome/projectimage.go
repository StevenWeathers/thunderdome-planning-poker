package thunderdome

import (
	"errors"
	"slices"
)

const (
	// ProjectImageMaxBytes is the largest image that can be uploaded to a project
	ProjectImageMaxBytes = 5 << 20
	// ProjectImagesMaxTotalBytes is the most a project's images may take up together
	ProjectImagesMaxTotalBytes = 200 << 20
)

// ProjectImageTypes are the image formats that can be uploaded. SVG is left out as it can carry scripts.
var ProjectImageTypes = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

var (
	// ErrImageNotFound is returned when the project has no such image
	ErrImageNotFound = errors.New("IMAGE_NOT_FOUND")
	// ErrImageInvalid is returned when an upload isn't one of the accepted image formats
	ErrImageInvalid = errors.New("IMAGE_INVALID")
	// ErrImageTooLarge is returned when an image is larger than ProjectImageMaxBytes
	ErrImageTooLarge = errors.New("IMAGE_TOO_LARGE")
	// ErrImageQuotaReached is returned when a project's images would exceed ProjectImagesMaxTotalBytes
	ErrImageQuotaReached = errors.New("IMAGE_QUOTA_REACHED")
)

// ProjectImage is an image uploaded to a project
type ProjectImage struct {
	ContentType string
	Data        []byte
}

// IsProjectImageType reports whether the content type can be uploaded
func IsProjectImageType(contentType string) bool {
	return slices.Contains(ProjectImageTypes, contentType)
}
