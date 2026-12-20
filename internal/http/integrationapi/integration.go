package integrationapi

import (
	"net/http"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
)

const dateLayout = "2006-01-02"

type connectionRequestBody struct {
	Provider string `json:"provider" validate:"required,max=64"`
	Name     string `json:"name" validate:"max=100"`
	Address  string `json:"address" validate:"required,max=2048"`
	Account  string `json:"account" validate:"max=320"`
	Token    string `json:"token" validate:"required,max=4096"`
	// ExpiresAt is the day the token expires, as YYYY-MM-DD, where known
	ExpiresAt string `json:"expiresAt" validate:"omitempty,datetime=2006-01-02"`
	// AllowWrite lets the connection change things in the tool, such as sending estimates
	AllowWrite bool `json:"allowWrite"`
} //	@name	http.connectionRequestBody

type connectionTokenRequestBody struct {
	Token     string `json:"token" validate:"required,max=4096"`
	ExpiresAt string `json:"expiresAt" validate:"omitempty,datetime=2006-01-02"`
} //	@name	http.connectionTokenRequestBody

// validIDs validates the named path values as UUIDs, writing the failure response when one isn't
func (s *Service) validIDs(w http.ResponseWriter, r *http.Request, names ...string) bool {
	for _, name := range names {
		if err := validate.Var(r.PathValue(name), "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return false
		}
	}

	return true
}

// expiryDate parses an already validated date, nil when there is none
func expiryDate(value string) *time.Time {
	date, err := time.Parse(dateLayout, value)
	if err != nil {
		return nil
	}

	return &date
}

// handleGetIntegrationProviders lists the tools that can be connected to
//
//	@Summary		Get Integration Providers
//	@Description	list the tools that can be connected to
//	@Tags			integration
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=[]integration.Descriptor}
//	@Router			/integration-providers [get]
func (s *Service) handleGetIntegrationProviders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		web.Success(w, http.StatusOK, s.IntegrationSvc.Providers(), nil)
	}
}

// handleGetUserConnections lists a user's connections, never with their secrets
//
//	@Summary		Get User Connections
//	@Description	list a user's connections to other tools, their tokens are never returned
//	@Tags			integration
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Connection}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections [get]
func (s *Service) handleGetUserConnections() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId") {
			return
		}
		connections, err := s.IntegrationSvc.List(r.Context(), connection.Actor(r.Context()), r.PathValue("userId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleGetUserConnections", err)
			return
		}

		web.Success(w, http.StatusOK, connections, nil)
	}
}

// handleCreateUserConnection saves a connection once the tool accepts it
//
//	@Summary		Create User Connection
//	@Description	connect to another tool, the connection is tested before it is saved. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId		path	string					true	"the user ID"
//	@Param			connection	body	connectionRequestBody	true	"new connection"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.Connection}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections [post]
func (s *Service) handleCreateUserConnection() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body connectionRequestBody
		if !s.validIDs(w, r, "userId") || !connection.ReadBody(w, r, &body) {
			return
		}
		connection.AllowSlowCall(w)

		conn, err := s.IntegrationSvc.Create(r.Context(), connection.Actor(r.Context()), r.PathValue("userId"),
			integration.NewConnection{
				Provider: body.Provider, Name: body.Name, Address: body.Address, Account: body.Account,
				Token: body.Token, ExpiresAt: expiryDate(body.ExpiresAt), AllowWrite: body.AllowWrite,
			})
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleCreateUserConnection", err)
			return
		}

		web.Success(w, http.StatusOK, conn, nil)
	}
}

// handleReplaceUserConnectionToken replaces a connection's token
//
//	@Summary		Replace User Connection Token
//	@Description	replace a connection's token, which is tested before it is saved. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string						true	"the user ID"
//	@Param			connectionId	path	string						true	"the connection ID"
//	@Param			token			body	connectionTokenRequestBody	true	"new token"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Connection}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/token [put]
func (s *Service) handleReplaceUserConnectionToken() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body connectionTokenRequestBody
		if !s.validIDs(w, r, "userId", "connectionId") || !connection.ReadBody(w, r, &body) {
			return
		}
		connection.AllowSlowCall(w)

		conn, err := s.IntegrationSvc.ReplaceToken(r.Context(), connection.Actor(r.Context()),
			r.PathValue("connectionId"), body.Token, expiryDate(body.ExpiresAt))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleReplaceUserConnectionToken", err)
			return
		}

		web.Success(w, http.StatusOK, conn, nil)
	}
}

// handleTestUserConnection checks that a connection still works
//
//	@Summary		Test User Connection
//	@Description	check that the other tool accepts a connection's token. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string	true	"the user ID"
//	@Param			connectionId	path	string	true	"the connection ID"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.ExternalAccount}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/test [post]
func (s *Service) handleTestUserConnection() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		connection.AllowSlowCall(w)

		account, err := s.IntegrationSvc.Test(r.Context(), connection.Actor(r.Context()), r.PathValue("connectionId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleTestUserConnection", err)
			return
		}

		web.Success(w, http.StatusOK, account, nil)
	}
}

// handleDeleteUserConnection removes a connection and its token
//
//	@Summary		Delete User Connection
//	@Description	remove a connection and its token. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string	true	"the user ID"
//	@Param			connectionId	path	string	true	"the connection ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId} [delete]
func (s *Service) handleDeleteUserConnection() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		err := s.IntegrationSvc.Delete(r.Context(), connection.Actor(r.Context()), r.PathValue("userId"),
			r.PathValue("connectionId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleDeleteUserConnection", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
