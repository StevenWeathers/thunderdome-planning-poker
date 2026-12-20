package web

import "strings"

// ProjectImageResponse names an uploaded image
type ProjectImageResponse struct {
	ID string `json:"id"`
} //	@name	http.projectImageResponse

// WebhookDeliveriesMaxLimit is the most deliveries one page of an endpoint's log holds
const WebhookDeliveriesMaxLimit = 50

type ProjectWebhookRequestBody struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
	// Active turns the webhook on or off, it is on when left out
	Active *bool `json:"active"`
} //	@name	http.projectWebhookRequestBody

// Trim trims the values typed in
func (b *ProjectWebhookRequestBody) Trim() {
	b.URL = strings.TrimSpace(b.URL)
}
