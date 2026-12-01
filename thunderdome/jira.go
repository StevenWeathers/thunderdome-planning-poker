package thunderdome

import (
	"encoding/json"
	"time"
)

type JiraInstance struct {
	ID         string `json:"id"`
	UserID     string `json:"user_id"`
	Host       string `json:"host"`
	ClientMail string `json:"client_mail"`
	// AccessToken is write only: it is for calling Jira, and is always empty in JSON
	AccessToken    string `json:"access_token"`
	JiraDataCenter bool   `json:"jira_data_center"` // Checkbox for enabling Jira Data Center
	// Status is the connection's, ok or reconnect
	Status      string    `json:"-"`
	CreatedDate time.Time `json:"created_date"`
	UpdatedDate time.Time `json:"updated_date"`
}

// MarshalJSON leaves the token out, so that nothing written as JSON can give it away. The field stays, empty, as
// clients of the API may expect it.
func (j JiraInstance) MarshalJSON() ([]byte, error) {
	type instance JiraInstance
	j.AccessToken = ""

	return json.Marshal(instance(j))
}
