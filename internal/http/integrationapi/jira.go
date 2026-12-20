package integrationapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	jira "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira/cloud"
	jira_data_center "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira/datacenter"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetUserJiraInstances gets a list of jira instances associated to user
//
//	@Summary		Get User Jira Instances
//	@Description	get list of Jira instances associated to user
//	@Tags			jira
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID to find jira instances for"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.JiraInstance}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/jira-instances [get]
func (s *Service) handleGetUserJiraInstances() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")

		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		instances, err := s.JiraDataSvc.FindInstancesByUserID(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleGetUserJiraInstances error", zap.Error(err), zap.String("entity_user_id", userID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, instances, nil)
	}
}

type jiraInstanceRequestBody struct {
	Host           string `json:"host" validate:"required,http_url"`
	ClientMail     string `json:"client_mail" validate:"required,email"`
	AccessToken    string `json:"access_token" validate:"required"`
	JiraDataCenter bool   `json:"jira_data_center"` // Checkbox for enabling Jira Data Center
} //	@name	http.jiraInstanceRequestBody

// handleJiraInstanceCreate creates a new Jira Instance
//
//	@Summary		Create Jira Instance
//	@Description	Creates a Jira Instance associated to user
//	@Tags			jira
//	@Produce		json
//	@Param			userId	path	string														true	"the user ID to associate jira instance to"
//	@Param			jira	body	jiraInstanceRequestBody										true	"new jira_instance object"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.JiraInstance}	"returns new jira instance"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/jira-instances [post]
func (s *Service) handleJiraInstanceCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")

		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		var req = jiraInstanceRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &req)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(req)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		instance, err := s.JiraDataSvc.CreateInstance(ctx, userID, req.Host, req.ClientMail, req.AccessToken, req.JiraDataCenter)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleJiraInstanceCreate error", zap.Error(err), zap.String("entity_user_id", userID),
				zap.String("session_user_id", sessionUserID), zap.Bool("jira_data_center", req.JiraDataCenter), zap.Stack("stacktrace"))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, instance, nil)
	}
}

// handleJiraInstanceUpdate updates a Jira Instance
//
//	@Summary		Update Jira Instance
//	@Description	Updates a Jira Instance associated to user
//	@Tags			jira
//	@Produce		json
//	@Param			userId		path	string														true	"the user ID jira instance associated to"
//	@Param			instanceId	path	string														true	"the jira_instance ID to update"
//	@Param			jira		body	jiraInstanceRequestBody										true	"updated jira_instance object"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.JiraInstance}	"returns updated jira instance"
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/jira-instances/{instanceId} [put]
func (s *Service) handleJiraInstanceUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		instanceID := r.PathValue("instanceId")

		iidErr := validate.Var(instanceID, "required,uuid")
		if iidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, iidErr.Error()))
			return
		}

		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var req = jiraInstanceRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &req)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(req)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		instance, err := s.JiraDataSvc.UpdateInstance(ctx, userID, instanceID, req.Host, req.ClientMail, req.AccessToken)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleJiraInstanceUpdate error", zap.Error(err), zap.String("entity_user_id", userID),
				zap.String("session_user_id", sessionUserID), zap.String("jira_instance_id", instanceID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, instance, nil)
	}
}

// handleJiraInstanceDelete deletes a Jira Instance
//
//	@Summary		Delete Jira Instance
//	@Description	Deletes a Jira Instance associated to user
//	@Tags			jira
//	@Produce		json
//	@Param			userId		path	string	true	"the user ID jira instance associated to"
//	@Param			instanceId	path	string	true	"the jira_instance ID to delete"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/jira-instances/{instanceId} [delete]
func (s *Service) handleJiraInstanceDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		instanceID := r.PathValue("instanceId")

		iidErr := validate.Var(instanceID, "required,uuid")
		if iidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, iidErr.Error()))
			return
		}

		userID := r.PathValue("userId")

		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.JiraDataSvc.DeleteInstance(ctx, userID, instanceID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleJiraInstanceDelete error", zap.Error(err), zap.String("entity_user_id", userID),
				zap.String("session_user_id", sessionUserID), zap.String("jira_instance_id", instanceID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type jiraStoryJQLSearchRequestBody struct {
	JQL string `json:"jql" validate:"required"`
	// StartAt pages Jira Data Center results
	StartAt    int `json:"startAt"`
	MaxResults int `json:"maxResults"`
	// NextPageToken pages Jira Cloud results, which ignore StartAt
	NextPageToken string `json:"nextPageToken"`
} //	@name	http.jiraStoryJQLSearchRequestBody

// handleJiraStoryJQLSearch queries Jira API for Stories by JQL
//
//	@Summary		Query Jira for Stories by JQL
//	@Description	Queries Jira Instance API for Stories by JQL
//	@Tags			jira
//	@Produce		json
//	@Param			userId		path	string							true	"the user ID associated to jira instance"
//	@Param			instanceId	path	string							true	"the jira_instance ID to query"
//	@Param			jira		body	jiraStoryJQLSearchRequestBody	true	"jql search request"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/jira-instances/{instanceId}/jql-story-search [post]
func (s *Service) handleJiraStoryJQLSearch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		instanceID := r.PathValue("instanceId")
		iidErr := validate.Var(instanceID, "required,uuid")
		if iidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, iidErr.Error()))
			return
		}

		var req = jiraStoryJQLSearchRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &req)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(req)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		fields := []string{"key", "summary", "priority", "issuetype", "description"}

		instance, err := s.JiraDataSvc.GetInstanceByID(ctx, instanceID)
		errorTitle := "handleJiraStoryJQLSearch error"
		if err != nil {
			s.logJiraSearchError(err, errorTitle, w, r, ctx, userID, instanceID, fields, req)
			return
		}
		// the search uses the instance's stored credentials, so only its owner may run it. Global admins pass the route
		// middleware for any user, so the signed in user is checked as well as the path.
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)
		if instance.UserID != userID || instance.UserID != sessionUserID {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "JIRA_INSTANCE_NOT_FOUND"))
			return
		}

		if instance.Status == thunderdome.ConnectionStatusReconnect {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID,
				"Jira rejected the access token, replace it on your profile"))
			return
		}

		// Jira can take longer than the server's write timeout
		connection.AllowSlowCall(w)

		// check here for DataCenter
		if instance.JiraDataCenter {

			jiraDataCenterClient, err := CreateNewJiraDataCenterInstance(instance, s.outboundClient())
			if err != nil {
				s.logJiraSearchError(err, errorTitle, w, r, ctx, userID, instanceID, fields, req)
				return
			}

			stories, err := jiraDataCenterClient.StoriesJQLSearch(ctx, req.JQL, fields, req.StartAt, req.MaxResults)
			if err != nil {
				s.jiraSearchFailure(err, errorTitle, w, r, ctx, userID, instanceID, fields, req)
				return
			}
			s.jiraSearchSucceeded(ctx, instanceID)
			web.Success(w, http.StatusOK, stories, nil)

		} else {

			jiraClient, err := CreateNewJiraInstance(instance, s.outboundClient())
			if err != nil {
				s.logJiraSearchError(err, errorTitle, w, r, ctx, userID, instanceID, fields, req)
				return
			}

			stories, err := jiraClient.StoriesJQLSearch(ctx, req.JQL, fields, req.MaxResults, req.NextPageToken)
			if err != nil {
				s.jiraSearchFailure(err, errorTitle, w, r, ctx, userID, instanceID, fields, req)
				return
			}
			s.jiraSearchSucceeded(ctx, instanceID)
			web.Success(w, http.StatusOK, stories, nil)
		}

	}

}
func CreateNewJiraDataCenterInstance(instance thunderdome.JiraInstance, httpClient *http.Client) (*jira_data_center.Client, error) {

	jiraClient, err := jira_data_center.New(jira_data_center.Config{
		InstanceHost:   instance.Host,
		ClientMail:     instance.ClientMail,
		JiraDataCenter: instance.JiraDataCenter,
		AccessToken:    instance.AccessToken,
		HTTPClient:     httpClient,
	})
	return jiraClient, err
}
func CreateNewJiraInstance(instance thunderdome.JiraInstance, httpClient *http.Client) (*jira.Client, error) {

	jiraClient, err := jira.New(jira.Config{
		InstanceHost:   instance.Host,
		ClientMail:     instance.ClientMail,
		JiraDataCenter: instance.JiraDataCenter,
		AccessToken:    instance.AccessToken,
		HTTPClient:     httpClient,
	})
	return jiraClient, err
}

func (s *Service) logJiraSearchError(err error, errorTitle string, w http.ResponseWriter, r *http.Request, ctx context.Context, userID string, instanceID string, fields []string, req jiraStoryJQLSearchRequestBody) {
	if err != nil {
		s.createJiraLoggerStructure(err, errorTitle, ctx, userID, instanceID, fields, req)
		web.Failure(w, http.StatusInternalServerError, err)
		return
	}
}

// jiraSearchFailure logs what went wrong and tells the user only what is safe to. The address is one a user typed, so
// what answers there, or why it couldn't be reached, is not passed on.
func (s *Service) jiraSearchFailure(err error, errorTitle string, w http.ResponseWriter, r *http.Request, ctx context.Context, userID string, instanceID string, fields []string, req jiraStoryJQLSearchRequestBody) {
	s.createJiraLoggerStructure(err, errorTitle, ctx, userID, instanceID, fields, req)

	message := "Could not search Jira, check the instance address and access token"
	var queryErr *jira_data_center.QueryError
	switch {
	case errors.As(err, &queryErr):
		message = queryErr.Message
	case errors.Is(err, models.ErrBadRequest):
		message = "Jira rejected the search, check the JQL"
	case errors.Is(err, models.ErrUnauthorized), errors.Is(err, jira_data_center.ErrUnauthorized):
		message = "Jira rejected the access token, replace it on your profile"
		if s.IntegrationSvc != nil {
			s.IntegrationSvc.Rejected(ctx, instanceID)
		}
	case errors.Is(err, httpx.ErrAddressNotAllowed):
		message = "This server does not allow connecting to that Jira address"
	}

	web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, message))
}

// jiraSearchSucceeded notes on the connection that it was used
func (s *Service) jiraSearchSucceeded(ctx context.Context, instanceID string) {
	if s.IntegrationSvc != nil {
		s.IntegrationSvc.Used(ctx, instanceID, integration.UsedForPokerImport)
	}
}

// outboundClient calls other tools at addresses people type
func (s *Service) outboundClient() *http.Client {
	if s.Outbound != nil {
		return s.Outbound
	}

	return httpx.New(httpx.Options{
		BlockPrivateAddresses: s.Config != nil && s.Config.IntegrationsBlockPrivateAddresses,
	})
}

func (s *Service) createJiraLoggerStructure(err error, errorTitle string, ctx context.Context, userID string, instanceID string, fields []string, req jiraStoryJQLSearchRequestBody) {
	s.Logger.Ctx(ctx).Error(
		errorTitle, zap.Error(err), zap.String("entity_user_id", userID),
		zap.String("session_user_id", ctx.Value(web.ContextKeyUserID).(string)), zap.String("jira_instance_id", instanceID),
		zap.Int("start_at", req.StartAt), zap.Int("max_results", req.MaxResults),
		zap.Any("jira_fields", fields))
}
