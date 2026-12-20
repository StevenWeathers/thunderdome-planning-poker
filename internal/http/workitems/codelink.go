package workitems

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/codehost"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// MaxCodeWebhookBodyBytes is the largest webhook taken from a code host, a push with many commits is far larger
// than the limit of other JSON requests
const MaxCodeWebhookBodyBytes = int64(5 << 20)

// isCodeWebhook tells if the request is a code host telling a project of its commits and pull requests
func IsCodeWebhook(r *http.Request, prefix string) bool {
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
	// Moved are the keys of the work items whose status the project's rules changed
	Moved []string `json:"moved"`
	// Skipped are the keys of the work items a rule couldn't move, because their workflow didn't allow it
	Skipped []string `json:"skipped"`
} //	@name	http.codeWebhookResult

// handleCodeWebhook takes the commits and pull requests a code host tells of and links them to the work items they name
//
//	@Summary		Receive Code Webhook
//	@Description	receives a webhook from GitHub, GitLab, Forgejo, Gitea or Bitbucket Cloud, or a generic JSON payload
//	@Description	for any other host, and links its commits and pull requests to the work items of the project they name,
//	@Description	such as TD-12 in a commit message, pull request title or description, or branch name. The host is told
//	@Description	from its event headers. The project's secret is given as a token query parameter, a bearer token, a
//	@Description	GitLab token header, or the HMAC signature GitHub, Forgejo and Gitea make. The generic payload is an
//	@Description	object, or a list of them, with kind (commit or pullRequest), repository, reference, url, title, status
//	@Description	(open, merged or closed), author, branch, text, draft and itemKeys. Where the project has status rules,
//	@Description	the response lists the keys of the work items that were moved, and those the workflow did not allow.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			token		query		string	false	"the project's webhook secret"
//	@Success		200			{object}	http.standardJsonResponse{data=codeWebhookResult}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		401			{object}	http.standardJsonResponse{}
//	@Failure		413			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Router			/projects/{projectId}/webhooks/code [post]
func (s *Service) handleCodeWebhook() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		ctx := r.Context()

		// a project without a secret answers like a wrong secret, so that it can't be told which projects exist
		secret, err := s.WorkItemDataSvc.GetCodeWebhookSecret(ctx, ids[0])
		if err != nil && !errors.Is(err, thunderdome.ErrCodeWebhookNotFound) {
			s.failures().WorkItem(w, r, "get code webhook secret", err)
			return
		}

		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxCodeWebhookBodyBytes))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, "REQUEST_TOO_LARGE"))
				return
			}
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if !codehost.Authorized(secret, r.Header, r.URL.Query(), body) {
			web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrCodeWebhookUnauthorized.Error()))
			return
		}

		events, err := codehost.Parse(r.Header, body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		result := codeWebhookResult{
			Events: len(events), Linked: make([]string, 0), Moved: make([]string, 0), Skipped: make([]string, 0),
		}
		add := func(into *[]string, keys []string) {
			for _, key := range keys {
				if !slices.Contains(*into, key) {
					*into = append(*into, key)
				}
			}
		}
		for _, event := range events {
			done, err := s.WorkItemDataSvc.RecordCodeEvent(ctx, ids[0], event)
			if errors.Is(err, thunderdome.ErrCodeEventInvalid) {
				// a host can't be told to send something else, one bad commit doesn't stop the rest
				continue
			}
			if err != nil {
				s.failures().WorkItem(w, r, "record code event", err)
				return
			}
			add(&result.Linked, done.Linked)
			add(&result.Moved, done.Moved)
			add(&result.Skipped, done.Skipped)
		}

		// the route is not announced like the others, as nobody is signed in, so those looking are told here
		if len(result.Moved) > 0 && s.ProjectLive != nil {
			s.ProjectLive.Publish(ids[0], "", projectlive.Change{Section: "items"})
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleGetCodeWebhook gets whether a project has a code webhook
//
//	@Summary		Get Project Code Webhook
//	@Description	gets when a project's code webhook was made, never its secret. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CodeWebhook}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/code-webhook [get]
func (s *Service) handleGetCodeWebhook() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		webhook, err := s.WorkItemDataSvc.GetCodeWebhook(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "get code webhook", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CodeWebhook}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/code-webhook [post]
func (s *Service) handleCodeWebhookRotate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		webhook, err := s.WorkItemDataSvc.RotateCodeWebhook(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "rotate code webhook", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
	}
}

// handleCodeWebhookDelete removes a project's code webhook
//
//	@Summary		Delete Project Code Webhook
//	@Description	removes a project's code webhook, hosts can no longer tell it of commits. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/code-webhook [delete]
func (s *Service) handleCodeWebhookDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteCodeWebhook(r.Context(), ids[0]); err != nil {
			s.failures().WorkItem(w, r, "delete code webhook", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemCodeLink}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/code-links [get]
func (s *Service) handleGetItemCodeLinks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		links, err := s.WorkItemDataSvc.ListItemCodeLinks(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "list item code links", err)
			return
		}

		web.Success(w, http.StatusOK, links, nil)
	}
}

// handleGetCodeStatusRules gets the statuses a project's pull requests move work items to
//
//	@Summary		Get Code Status Rules
//	@Description	gets the status work items move to when a pull request that names them is opened, merged or closed
//	@Description	without being merged, by event. An event without one moves nothing. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CodeStatusRules}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/code-webhook/status-rules [get]
func (s *Service) handleGetCodeStatusRules() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		rules, err := s.WorkItemDataSvc.GetCodeStatusRules(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "get code status rules", err)
			return
		}

		web.Success(w, http.StatusOK, rules, nil)
	}
}

// handleSetCodeStatusRules sets the statuses a project's pull requests move work items to
//
//	@Summary		Set Code Status Rules
//	@Description	sets the status work items move to when a pull request that names them is opened (not as a draft),
//	@Description	merged or closed without being merged, by event with the ID of a status the project offers. Events
//	@Description	left out, or given an empty status, move nothing. A merged pull request only moves the work items it
//	@Description	says it finishes, as in "Fixes TD-12", or has in its branch name. A move the work item's workflow does
//	@Description	not allow is left undone and shown in its history. Project admins only.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			rules		body		thunderdome.CodeStatusRules	true	"the status ID by event: opened, merged or closed"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CodeStatusRules}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/code-webhook/status-rules [put]
func (s *Service) handleSetCodeStatusRules() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		rules := thunderdome.CodeStatusRules{}
		if !web.DecodeBody(w, r, &rules) {
			return
		}
		if err := rules.Normalize(); err != nil {
			s.failures().WorkItem(w, r, "set code status rules", err)
			return
		}

		if err := s.WorkItemDataSvc.SetCodeStatusRules(r.Context(), ids[0], rules); err != nil {
			s.failures().WorkItem(w, r, "set code status rules", err)
			return
		}

		web.Success(w, http.StatusOK, rules, nil)
	}
}
