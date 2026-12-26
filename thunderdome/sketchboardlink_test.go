package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSketchboardAppLink(t *testing.T) {
	id := "0f8fad5b-d9cb-469f-a165-70867728950e"
	for _, link := range []string{
		"/projects/" + id + "/items/" + id, "/projects/" + id + "/diagrams/" + id, "/sketchboards/" + id,
		"/team/" + id + "/services/" + id, "/organization/" + id + "/services/" + id,
		"/organization/" + id + "/department/" + id + "/services/" + id,
	} {
		assert.True(t, SketchboardAppLink(link), link)
		assert.True(t, validSketchLink(link), link)
	}
	for _, link := range []string{
		"/", "//example.com/sketchboards/" + id, "/admin", "/sketchboards/" + id + "/../../admin",
		"/projects/x/items/" + id, "sketchboards/" + id,
	} {
		assert.False(t, SketchboardAppLink(link), link)
		assert.False(t, validSketchLink(link), link)
	}
}
