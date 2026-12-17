package mcpoauth

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/zitadel/oidc/v3/pkg/oidc"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Registration is open to anyone who can reach the instance, so what it may store is small
const (
	registrationMaxBytes     = 16 << 10
	registrationMaxRedirects = 5
	registrationMaxURIBytes  = 512
)

func registrationError(w http.ResponseWriter, code string, description string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": code, "error_description": description})
}

// Register is Dynamic Client Registration (RFC 7591), for apps without a Client ID Metadata Document. Every app gets
// a public client, whatever it asks for, which the RFC lets the server decide.
func (s *Server) Register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	var metadata struct {
		ClientName    string   `json:"client_name"`
		RedirectURIs  []string `json:"redirect_uris"`
		GrantTypes    []string `json:"grant_types"`
		ResponseTypes []string `json:"response_types"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, registrationMaxBytes)).Decode(&metadata); err != nil {
		registrationError(w, "invalid_client_metadata", "the body isn't JSON or is too large")
		return
	}
	if len(metadata.RedirectURIs) == 0 || len(metadata.RedirectURIs) > registrationMaxRedirects {
		registrationError(w, "invalid_redirect_uri", "give between 1 and 5 redirect_uris")
		return
	}
	for _, uri := range metadata.RedirectURIs {
		if len(uri) > registrationMaxURIBytes || !validRedirectURI(uri) {
			registrationError(w, "invalid_redirect_uri", "redirect_uris must be HTTPS, or HTTP to a loopback address")
			return
		}
	}
	if len(metadata.GrantTypes) > 0 && !slices.Contains(metadata.GrantTypes, string(oidc.GrantTypeCode)) {
		registrationError(w, "invalid_client_metadata", "only the authorization_code grant is supported")
		return
	}
	if len(metadata.ResponseTypes) > 0 && !slices.Contains(metadata.ResponseTypes, string(oidc.ResponseTypeCode)) {
		registrationError(w, "invalid_client_metadata", "only the code response_type is supported")
		return
	}

	name := clientName(metadata.ClientName, metadata.RedirectURIs[0])
	registered, err := s.config.Data.CreateClient(r.Context(), thunderdome.MCPOAuthClient{
		Name: name, RedirectURIs: metadata.RedirectURIs,
	})
	if err != nil {
		if s.config.OnError != nil {
			s.config.OnError(r.Context(), err)
		}
		writeError(w, http.StatusInternalServerError, oidc.ErrServerError())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"client_id":                  registered.ID,
		"client_id_issued_at":        registered.CreatedDate.Unix(),
		"client_name":                registered.Name,
		"redirect_uris":              registered.RedirectURIs,
		"grant_types":                []string{string(oidc.GrantTypeCode), string(oidc.GrantTypeRefreshToken)},
		"response_types":             []string{string(oidc.ResponseTypeCode)},
		"token_endpoint_auth_method": string(oidc.AuthMethodNone),
		"scope":                      strings.Join(grantedScopes(), " "),
	})
}
