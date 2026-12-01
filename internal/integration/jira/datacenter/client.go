package datacenter

import (
	"net/http"
	"net/url"

	jira "github.com/andygrunwald/go-jira/v2/onpremise"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
)

// New creates a new JIRA client
func New(config Config) (*Client, error) {
	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = httpx.New(httpx.Options{})
	}
	// a copy, so that the token is not added to the shared client
	authorized := *httpClient
	authorized.Transport = &jira.BearerAuthTransport{Token: config.AccessToken, Transport: httpClient.Transport}
	instance, err := jira.NewClient(config.InstanceHost, &authorized)
	if err != nil {
		return nil, err
	}
	site, err := url.Parse(config.InstanceHost)
	if err != nil {
		return nil, err
	}

	return &Client{
		instance: instance,
		http:     httpClient,
		site:     site,
		authorize: func(req *http.Request) {
			req.Header.Set("Authorization", "Bearer "+config.AccessToken)
		},
	}, nil
}
