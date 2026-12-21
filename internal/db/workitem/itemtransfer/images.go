package itemtransfer

import (
	"regexp"
	"strings"
)

// Images points the pictures of moving rich text at copies in the target project, copying each image once
type Images struct {
	target  string
	pattern *regexp.Regexp
	copier  func(imageID string) (string, error)
	copies  map[string]string
}

// NewImages rewrites the addresses of the source project's images. copier copies an image to the target project and
// gives the copy's ID, or nothing when the source has no such image, whose address is then left as it is.
func NewImages(sourceProjectID string, targetProjectID string, copier func(imageID string) (string, error)) *Images {
	return &Images{
		target: targetProjectID,
		// the address of a project's image in rich text, capturing the image's ID
		pattern: regexp.MustCompile(`(?i)/api/projects/` + regexp.QuoteMeta(sourceProjectID) + `/images/` +
			`([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`),
		copier: copier,
		copies: make(map[string]string),
	}
}

// Rewrite points the images in rich text to their copies. Images stay where they are for the items that don't move.
func (c *Images) Rewrite(text string) (string, error) {
	var failure error
	rewritten := c.pattern.ReplaceAllStringFunc(text, func(match string) string {
		id := strings.ToLower(c.pattern.FindStringSubmatch(match)[1])
		copied, done := c.copies[id]
		if !done {
			var err error
			if copied, err = c.copier(id); err != nil {
				failure = err
				return match
			}
			c.copies[id] = copied
		}
		if copied == "" {
			return match
		}

		return "/api/projects/" + c.target + "/images/" + copied
	})

	return rewritten, failure
}
