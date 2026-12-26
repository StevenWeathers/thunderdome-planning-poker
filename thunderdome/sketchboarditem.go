package thunderdome

// ItemSketchboard is a sketchboard of a work item's project that is about the item
type ItemSketchboard struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Attached is whether it was attached to the item, and OnShape whether an element of it links to the item
	Attached bool `json:"attached"`
	OnShape  bool `json:"onShape"`
}
