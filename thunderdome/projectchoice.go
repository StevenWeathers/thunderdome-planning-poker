package thunderdome

// ProjectChoice is a project something can be put into
type ProjectChoice struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	ProjectKey string `json:"projectKey"`
}
