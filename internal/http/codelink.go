package http

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/codehost"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// maxCodeWebhookBodyBytes is the largest webhook taken from a code host, a push with many commits is far larger
// than the limit of other JSON requests
const maxCodeWebhookBodyBytes = int64(5 << 20)

// isCodeWebhook tells if the request is a code host telling a project of its commits and pull requests
func isCodeWebhook(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/projects/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	parts := strings.Split(rest, "/")

	return len(parts) == 3 && parts[0] != "" && parts[1] == "webhooks" && parts[2] == "code"
}

type codeWebhookResult struct {
	// Events is how many commits and pull requests the webhook told of
	Events int `json:"events"`
	// Linked are the keys of the work items they were linked to
	Linked []string `json:"linked"`
}

// handleCodeWebhook takes the commits and pull requests a code host tells of and links them to the work items they name
//
//	@Summary		Receive Code Webhook
//	@Description	receives a webhook from GitHub, GitLab, Forgejo, Gitea or Bitbucket Cloud, or a generic JSON payload
//	@Description	for any other host, and links its commits and pull requests to the work items of the project they name,
//	@Description	such as TD-12 in a commit message, pull request title or description, or branch name. The host is told
//	@Description	from its event headers. The project's secret is given as a token query parameter, a bearer token, a
//	@Description	GitLab token header, or the HMAC signature GitHub, Forgejo and Gitea make. The generic payload is an
//	@Description	object, or a list of them, with kind (commit or pullRequest), repository, reference, url, title, status
//	@Description	(open, merged or closed), author, branch, text and itemKeys.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			token		query		string	false	"the project's webhook secret"
//	@Success		200			{object}	standardJsonResponse{data=codeWebhookResult}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		401			{object}	standardJsonResponse{}
//	@Failure		413			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Router			/projects/{projectId}/webhooks/code [post]
func (s *Service) handleCodeWebhook() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		ctx := r.Context()

		// a project without a secret answers like a wrong secret, so that it can't be told which projects exist
		secret, err := s.WorkItemDataSvc.GetCodeWebhookSecret(ctx, ids[0])
		if err != nil && !errors.Is(err, thunderdome.ErrCodeWebhookNotFound) {
			s.workItemFailure(w, r, "get code webhook secret", err)
			return
		}

		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCodeWebhookBodyBytes))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				s.Failure(w, r, http.StatusRequestEntityTooLarge, Errorf(EINVALID, "REQUEST_TOO_LARGE"))
				return
			}
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		if !codehost.Authorized(secret, r.Header, r.URL.Query(), body) {
			s.Failure(w, r, http.StatusUnauthorized, Errorf(EUNAUTHORIZED, thunderdome.ErrCodeWebhookUnauthorized.Error()))
			return
		}

		events, err := codehost.Parse(r.Header, body)
		if err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		result := codeWebhookResult{Events: len(events), Linked: make([]string, 0)}
		seen := map[string]bool{}
		for _, event := range events {
			keys, err := s.WorkItemDataSvc.RecordCodeEvent(ctx, ids[0], event)
			if errors.Is(err, thunderdome.ErrCodeEventInvalid) {
				// a host can't be told to send something else, one bad commit doesn't stop the rest
				continue
			}
			if err != nil {
				s.workItemFailure(w, r, "record code event", err)
				return
			}
			for _, key := range keys {
				if !seen[key] {
					seen[key] = true
					result.Linked = append(result.Linked, key)
				}
			}
		}

		s.Success(w, r, http.StatusOK, result, nil)
	}
}

// handleGetCodeWebhook gets whether a project has a code webhook
//
//	@Summary		Get Project Code Webhook
//	@Description	gets when a project's code webhook was made, never its secret. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.CodeWebhook}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/code-webhook [get]
func (s *Service) handleGetCodeWebhook() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		webhook, err := s.WorkItemDataSvc.GetCodeWebhook(r.Context(), ids[0])
		if err != nil {
			s.workItemFailure(w, r, "get code webhook", err)
			return
		}

		s.Success(w, r, http.StatusOK, webhook, nil)
	}
}

// handleCodeWebhookRotate makes a project's code webhook or replaces its secret
//
//	@Summary		Rotate Project Code Webhook
//	@Description	makes a project's code webhook, or replaces its secret so that the old one stops working. The secret
//	@Description	is in the response only, it can't be read again. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.CodeWebhook}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/code-webhook [post]
func (s *Service) handleCodeWebhookRotate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		webhook, err := s.WorkItemDataSvc.RotateCodeWebhook(r.Context(), ids[0])
		if err != nil {
			s.workItemFailure(w, r, "rotate code webhook", err)
			return
		}

		s.Success(w, r, http.StatusOK, webhook, nil)
	}
}

// handleCodeWebhookDelete removes a project's code webhook
//
//	@Summary		Delete Project Code Webhook
//	@Description	removes a project's code webhook, hosts can no longer tell it of commits. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/code-webhook [delete]
func (s *Service) handleCodeWebhookDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteCodeWebhook(r.Context(), ids[0]); err != nil {
			s.workItemFailure(w, r, "delete code webhook", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleGetItemCodeLinks gets the commits and pull requests that mention a work item
//
//	@Summary		Get Item Code Links
//	@Description	get the commits and pull requests that mention a work item, newest first
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	standardJsonResponse{data=[]thunderdome.ItemCodeLink}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/code-links [get]
func (s *Service) handleGetItemCodeLinks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		links, err := s.WorkItemDataSvc.ListItemCodeLinks(r.Context(), ids[0], ids[1])
		if err != nil {
			s.workItemFailure(w, r, "list item code links", err)
			return
		}

		s.Success(w, r, http.StatusOK, links, nil)
	}
}
