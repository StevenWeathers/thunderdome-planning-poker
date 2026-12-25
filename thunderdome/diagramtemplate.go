package thunderdome

import (
	"errors"
	"time"
)

// DiagramTemplatesMax is the most templates a project keeps
const DiagramTemplatesMax = 50

var (
	ErrDiagramTemplateNotFound     = errors.New("DIAGRAM_TEMPLATE_NOT_FOUND")
	ErrDiagramTemplateExists       = errors.New("DIAGRAM_TEMPLATE_EXISTS")
	ErrDiagramTemplateLimitReached = errors.New("DIAGRAM_TEMPLATE_LIMIT_REACHED")
)

// DiagramTemplate is a drawing a project keeps to start new diagrams from
type DiagramTemplate struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Data      DiagramData `json:"data"`
	CreatedAt time.Time   `json:"createdAt"`
}
