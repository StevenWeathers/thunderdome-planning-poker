package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IntegrationSvc manages connections to other tools, applying who may use them
type IntegrationSvc interface {
	Providers() []integration.Descriptor
	List(ctx context.Context, actor integration.Actor, ownerID string) ([]thunderdome.Connection, error)
	Create(ctx context.Context, actor integration.Actor, ownerID string, input integration.NewConnection) (thunderdome.Connection, error)
	ReplaceToken(ctx context.Context, actor integration.Actor, connectionID string, token string, expiresAt *time.Time) (thunderdome.Connection, error)
	Test(ctx context.Context, actor integration.Actor, connectionID string) (thunderdome.ExternalAccount, error)
	Search(ctx context.Context, actor integration.Actor, connectionID string, query string, cursor string) (thunderdome.IssuePage, error)
	Issues(ctx context.Context, actor integration.Actor, connectionID string, keys []string) (thunderdome.Connection, []thunderdome.ExternalIssue, error)
	Delete(ctx context.Context, actor integration.Actor, ownerID string, connectionID string) error
	SetAllowWrite(ctx context.Context, actor integration.Actor, connectionID string, allow bool) (thunderdome.Connection, error)
	GameEstimates(ctx context.Context, pokerID string) (thunderdome.GameEstimates, error)
	SetSendEstimates(ctx context.Context, pokerID string, enabled bool) error
	QueueEstimate(ctx context.Context, pokerID string, userID string, storyID string) error
	EstimateFields(ctx context.Context, actor integration.Actor, pokerID string, storyID string) ([]thunderdome.EstimateField, string, error)
	SetEstimateField(ctx context.Context, actor integration.Actor, pokerID string, storyID string, fieldID string) error
	Projects(ctx context.Context, actor integration.Actor, connectionID string, query string) ([]thunderdome.Container, error)
	ProjectIssueTypes(ctx context.Context, actor integration.Actor, connectionID string, projectKey string) ([]thunderdome.IssueType, error)
	StartImport(ctx context.Context, actor integration.Actor, projectID string, connectionID string, containerKey string) (thunderdome.ProjectImport, error)
	StartFileImport(ctx context.Context, actor integration.Actor, projectID string, source thunderdome.ProjectImport, items []thunderdome.ImportItem) (thunderdome.ProjectImport, error)
	GetImport(ctx context.Context, projectID string, importID string) (thunderdome.ProjectImport, error)
	CancelImport(ctx context.Context, projectID string, importID string) error
	StartImportRun(ctx context.Context, projectID string, importID string, canCreate bool) error
	CurrentImport(ctx context.Context, projectID string) (thunderdome.ProjectImport, error)
	ImportMappingOptions(ctx context.Context, projectID string, importID string, canCreate bool) (thunderdome.ImportMappingOptions, error)
	SaveImportMapping(ctx context.Context, projectID string, importID string, canCreate bool, mapping thunderdome.ImportMapping) (thunderdome.ImportPreview, error)
	Containers(ctx context.Context, actor integration.Actor, connectionID string, query string) ([]thunderdome.Container, error)
	IssueTypes(ctx context.Context, actor integration.Actor, connectionID string, containerKey string) ([]thunderdome.IssueType, error)
	CreateIssue(ctx context.Context, actor integration.Actor, target thunderdome.IssueTarget, request integration.CreateIssueRequest) (thunderdome.IssueLink, error)
	Spaces(ctx context.Context, actor integration.Actor, connectionID string, query string) ([]thunderdome.Container, error)
	Pages(ctx context.Context, actor integration.Actor, connectionID string, spaceKey string, query string) ([]thunderdome.PageParent, error)
	PublishPage(ctx context.Context, actor integration.Actor, connectionID string, page thunderdome.NewPage) (thunderdome.PublishedPage, error)
	// ReadSpace reads the pages of a wiki space, to be imported
	ReadSpace(ctx context.Context, actor integration.Actor, connectionID string, spaceKey string, max int) (wikiimport.Source, error)
	// WikiPages lists the pages a connection can read, to choose which to import into a wiki
	WikiPages(ctx context.Context, actor integration.Actor, connectionID string) ([]wikiimport.NotionPage, error)
	// ReadWikiPages reads the pages chosen, and those under them, to be imported into a wiki
	ReadWikiPages(ctx context.Context, actor integration.Actor, connectionID string, pageIDs []string) (wikiimport.Source, error)
	SessionLinks(ctx context.Context, kind string, sessionID string) ([]*thunderdome.IssueLink, error)
	DismissLink(ctx context.Context, kind string, sessionID string, linkID string) error
	// WakeJobs has queued jobs run now, and SetStoriesNotifier gives what is told when a job changes a game's stories
	WakeJobs()
	SetStoriesNotifier(notify func(pokerID string))
	// Used and Rejected record the outcome of a call made with a connection
	Used(ctx context.Context, connectionID string, usedFor string)
	Rejected(ctx context.Context, connectionID string)
}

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
}

type connectionTokenRequestBody struct {
	Token     string `json:"token" validate:"required,max=4096"`
	ExpiresAt string `json:"expiresAt" validate:"omitempty,datetime=2006-01-02"`
}

func integrationActor(ctx context.Context) integration.Actor {
	userID, _ := ctx.Value(contextKeyUserID).(string)
	userType, _ := ctx.Value(contextKeyUserType).(string)

	return integration.Actor{UserID: userID, IsAdmin: userType == thunderdome.AdminUserType}
}

// the errors a person can act on, by the status they are sent with. None is 401, which would sign the person out.
var connectionErrors = map[int][]error{
	http.StatusNotFound: {
		thunderdome.ErrConnectionNotFound, thunderdome.ErrIssueTargetNotFound, thunderdome.ErrIssueLinkNotFound,
		thunderdome.ErrImportNotFound,
	},
	http.StatusConflict: {
		thunderdome.ErrIssueExists, thunderdome.ErrIssueCreationPending, thunderdome.ErrImportActive,
		thunderdome.ErrImportState,
	},
	http.StatusRequestEntityTooLarge: {thunderdome.ErrImportFileTooLarge},
	http.StatusForbidden: {
		thunderdome.ErrConnectionOwnerOnly, thunderdome.ErrConnectionSubscriptionNeeded, thunderdome.ErrImportCreateForbidden, thunderdome.ErrImportFileDisabled,
	},
	http.StatusBadRequest: {
		thunderdome.ErrConnectionProviderUnknown, thunderdome.ErrConnectionAddressInvalid,
		thunderdome.ErrConnectionAccountRequired, thunderdome.ErrConnectionInvalid,
		thunderdome.ErrConnectionAddressNotAllowed, thunderdome.ErrConnectionUnauthorized,
		thunderdome.ErrConnectionFailed, thunderdome.ErrConnectionReconnectRequired,
		thunderdome.ErrConnectionUnsupported, thunderdome.ErrIssueSelectionInvalid,
		thunderdome.ErrConnectionReadOnly, thunderdome.ErrEstimateFieldInvalid, thunderdome.ErrEstimateStoryNotLinked,
		thunderdome.ErrIssueInvalid, thunderdome.ErrPageInvalid, thunderdome.ErrPageOutcomeUnknown, thunderdome.ErrIssueOutcomeUnknown, thunderdome.ErrImportMappingInvalid,
		thunderdome.ErrImportFileInvalid, thunderdome.ErrImportFileEmpty, thunderdome.ErrImportFileTooMany,
		thunderdome.ErrImportFileDuplicateKey,
	},
}

func (s *Service) connectionFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	// the tool's explanation of a rejected search is what lets someone correct it
	var queryErr *thunderdome.IssueQueryError
	if errors.As(err, &queryErr) {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, queryErr.Error()))
		return
	}
	// likewise why it turned down a change, such as a field it requires
	var refused *thunderdome.WriteRefusedError
	if errors.As(err, &refused) {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.IssueRefusedCode+": "+refused.Message))
		return
	}

	for status, known := range connectionErrors {
		if i := slices.IndexFunc(known, func(e error) bool { return errors.Is(err, e) }); i >= 0 {
			s.Failure(w, r, status, Errorf(EINVALID, known[i].Error()))
			return
		}
	}

	sessionUserID, _ := r.Context().Value(contextKeyUserID).(string)
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err), zap.String("session_user_id", sessionUserID),
		zap.String("entity_user_id", r.PathValue("userId")), zap.String("connection_id", r.PathValue("connectionId")))
	s.Failure(w, r, http.StatusInternalServerError, err)
}

// validIDs validates the named path values as UUIDs, writing the failure response when one isn't
func (s *Service) validIDs(w http.ResponseWriter, r *http.Request, names ...string) bool {
	for _, name := range names {
		if err := validate.Var(r.PathValue(name), "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return false
		}
	}

	return true
}

// readConnectionBody decodes and validates a request body. Errors don't repeat the body, which holds a token.
func (s *Service) readConnectionBody(w http.ResponseWriter, r *http.Request, into any) bool {
	body, err := io.ReadAll(r.Body)
	if err == nil {
		err = json.Unmarshal(body, into)
	}
	if err == nil {
		err = validate.Struct(into)
	}
	if err != nil {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrConnectionInvalid.Error()))
		return false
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

// allowSlowCall gives a call to another tool longer than the server's write timeout
func allowSlowCall(w http.ResponseWriter) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(httpx.DefaultTimeout + 5*time.Second))
}

// handleGetIntegrationProviders lists the tools that can be connected to
//
//	@Summary		Get Integration Providers
//	@Description	list the tools that can be connected to
//	@Tags			integration
//	@Produce		json
//	@Success		200	object	standardJsonResponse{data=[]integration.Descriptor}
//	@Router			/integration-providers [get]
func (s *Service) handleGetIntegrationProviders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.Success(w, r, http.StatusOK, s.IntegrationSvc.Providers(), nil)
	}
}

// handleGetUserConnections lists a user's connections, never with their secrets
//
//	@Summary		Get User Connections
//	@Description	list a user's connections to other tools, their tokens are never returned
//	@Tags			integration
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	standardJsonResponse{data=[]thunderdome.Connection}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Router			/users/{userId}/connections [get]
func (s *Service) handleGetUserConnections() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId") {
			return
		}
		connections, err := s.IntegrationSvc.List(r.Context(), integrationActor(r.Context()), r.PathValue("userId"))
		if err != nil {
			s.connectionFailure(w, r, "handleGetUserConnections", err)
			return
		}

		s.Success(w, r, http.StatusOK, connections, nil)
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
//	@Success		200			object	standardJsonResponse{data=thunderdome.Connection}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		403			object	standardJsonResponse{}
//	@Failure		500			object	standardJsonResponse{}
//	@Router			/users/{userId}/connections [post]
func (s *Service) handleCreateUserConnection() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body connectionRequestBody
		if !s.validIDs(w, r, "userId") || !s.readConnectionBody(w, r, &body) {
			return
		}
		allowSlowCall(w)

		conn, err := s.IntegrationSvc.Create(r.Context(), integrationActor(r.Context()), r.PathValue("userId"),
			integration.NewConnection{
				Provider: body.Provider, Name: body.Name, Address: body.Address, Account: body.Account,
				Token: body.Token, ExpiresAt: expiryDate(body.ExpiresAt), AllowWrite: body.AllowWrite,
			})
		if err != nil {
			s.connectionFailure(w, r, "handleCreateUserConnection", err)
			return
		}

		s.Success(w, r, http.StatusOK, conn, nil)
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
//	@Success		200				object	standardJsonResponse{data=thunderdome.Connection}
//	@Failure		400				object	standardJsonResponse{}
//	@Failure		404				object	standardJsonResponse{}
//	@Failure		500				object	standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/token [put]
func (s *Service) handleReplaceUserConnectionToken() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body connectionTokenRequestBody
		if !s.validIDs(w, r, "userId", "connectionId") || !s.readConnectionBody(w, r, &body) {
			return
		}
		allowSlowCall(w)

		conn, err := s.IntegrationSvc.ReplaceToken(r.Context(), integrationActor(r.Context()),
			r.PathValue("connectionId"), body.Token, expiryDate(body.ExpiresAt))
		if err != nil {
			s.connectionFailure(w, r, "handleReplaceUserConnectionToken", err)
			return
		}

		s.Success(w, r, http.StatusOK, conn, nil)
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
//	@Success		200				object	standardJsonResponse{data=thunderdome.ExternalAccount}
//	@Failure		400				object	standardJsonResponse{}
//	@Failure		404				object	standardJsonResponse{}
//	@Failure		500				object	standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/test [post]
func (s *Service) handleTestUserConnection() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		allowSlowCall(w)

		account, err := s.IntegrationSvc.Test(r.Context(), integrationActor(r.Context()), r.PathValue("connectionId"))
		if err != nil {
			s.connectionFailure(w, r, "handleTestUserConnection", err)
			return
		}

		s.Success(w, r, http.StatusOK, account, nil)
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
//	@Success		200				object	standardJsonResponse{}
//	@Failure		403				object	standardJsonResponse{}
//	@Failure		404				object	standardJsonResponse{}
//	@Failure		500				object	standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId} [delete]
func (s *Service) handleDeleteUserConnection() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		err := s.IntegrationSvc.Delete(r.Context(), integrationActor(r.Context()), r.PathValue("userId"),
			r.PathValue("connectionId"))
		if err != nil {
			s.connectionFailure(w, r, "handleDeleteUserConnection", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
