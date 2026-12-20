package wikiapi

import (
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiQuestionRequestBody struct {
	Title    string `json:"title" validate:"required"`
	BodyHTML string `json:"bodyHtml"`
	// PageID is the page the question is about, left out for none
	PageID   string   `json:"pageId" validate:"omitempty,uuid"`
	LabelIDs []string `json:"labelIds" validate:"max=10,dive,uuid"`
} //	@name	http.wikiQuestionRequestBody

type wikiAnswerRequestBody struct {
	BodyHTML string `json:"bodyHtml" validate:"required"`
} //	@name	http.wikiAnswerRequestBody

type wikiQuestionClosedRequestBody struct {
	Closed bool `json:"closed"`
} //	@name	http.wikiQuestionClosedRequestBody

type wikiQuestionAcceptRequestBody struct {
	// AnswerID is the answer chosen, left out to take the choice back
	AnswerID string `json:"answerId" validate:"omitempty,uuid"`
} //	@name	http.wikiQuestionAcceptRequestBody

type wikiAnswerVoteRequestBody struct {
	Voted bool `json:"voted"`
} //	@name	http.wikiAnswerVoteRequestBody

type wikiAnswerPromoteRequestBody struct {
	// PageID is a page to add the answer to the end of, left out to make a new page
	PageID string `json:"pageId" validate:"omitempty,uuid"`
	// ParentID is the page a new page goes under, left out for the top
	ParentID string `json:"parentId" validate:"omitempty,uuid"`
	// Title is a new page's, the question's when left out
	Title string `json:"title" validate:"max=200"`
} //	@name	http.wikiAnswerPromoteRequestBody

type wikiQuestionCreated struct {
	ID string `json:"id"`
} //	@name	http.wikiQuestionCreated

type wikiAnswerCreated struct {
	ID string `json:"id"`
} //	@name	http.wikiAnswerCreated

type wikiAnswerPromoted struct {
	PageID string `json:"pageId"`
} //	@name	http.wikiAnswerPromoted

// wikiQuestionTarget is which wiki a request about its questions is for, who is asking, and the IDs its route names
type wikiQuestionTarget struct {
	access wikiAccess
	wikiID string
	userID string
	ids    []string
}

// wikiQuestionRequest reads what a request about questions is for, answering for itself when it can't
func (s *Service) wikiQuestionRequest(w http.ResponseWriter, r *http.Request, pathName string, names ...string) (
	target wikiQuestionTarget, ok bool,
) {
	target.access, ok = s.wikiRequest(w, r, pathName)
	if !ok {
		return target, false
	}
	if len(names) > 0 {
		if target.ids, ok = web.PathIDs(w, r, names...); !ok {
			return target, false
		}
	}
	wikiID, err := s.WikiDataSvc.EnsureWiki(r.Context(), target.access.scope)
	if err != nil {
		s.wikiFailure(w, r, "get wiki", err)
		return target, false
	}
	target.wikiID = wikiID
	target.userID, _ = r.Context().Value(web.ContextKeyUserID).(string)

	return target, true
}

func (b *wikiQuestionRequestBody) input() thunderdome.WikiQuestionInput {
	return thunderdome.WikiQuestionInput{Title: b.Title, BodyHTML: b.BodyHTML, PageID: b.PageID, LabelIDs: b.LabelIDs}
}

// handleGetWikiQuestions lists the questions of a wiki
//
//	@Summary		Get Wiki Questions
//	@Description	gets a page of the questions asked in a wiki that the person can read, those with something new first.
//	@Description	Those about a page they can't read are left out. filter narrows them to those without answers, with
//	@Description	answers or asked by the person, and q to those holding all the words, where a word that starts with # is a
//	@Description	label.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			filter			query		string	false	"all, unanswered, answered or mine"
//	@Param			q				query		string	false	"the words to search the titles and text for"
//	@Param			pageId			query		string	false	"only the questions about this page"
//	@Param			limit			query		int		false	"Max number of results to return, at most 100"
//	@Param			offset			query		int		false	"Starting point to return rows from"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiQuestionSummary}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions [get]
//	@Router			/teams/{teamId}/wiki/questions [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions [get]
//	@Router			/organizations/{orgId}/wiki/questions [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions [get]
func (s *Service) handleGetWikiQuestions(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName)
		if !ok {
			return
		}
		query := r.URL.Query()
		params := thunderdome.WikiQuestionParams{
			Filter: query.Get("filter"), Search: strings.TrimSpace(query.Get("q")), PageID: query.Get("pageId"),
		}
		if params.Filter != "" && !slices.Contains(thunderdome.WikiQuestionFilters, params.Filter) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid filter"))
			return
		}
		if utf8.RuneCountInString(params.Search) > thunderdome.ItemSearchMaxLength {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid q"))
			return
		}
		if params.PageID != "" {
			if err := validate.Var(params.PageID, "uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid pageId"))
				return
			}
		}
		params.Limit, params.Offset = web.LimitOffset(r)
		params.Limit = min(params.Limit, thunderdome.ItemListMaxLimit)

		questions, count, err := s.WikiDataSvc.ListQuestions(r.Context(), target.wikiID, target.userID, params)
		if err != nil {
			s.wikiFailure(w, r, "list wiki questions", err)
			return
		}

		web.Success(w, http.StatusOK, questions, &web.Pagination{Count: count, Offset: params.Offset, Limit: params.Limit})
	}
}

// handleGetWikiQuestion gets a question of a wiki with its answers
//
//	@Summary		Get Wiki Question
//	@Description	gets a question with its answers, the one accepted first and then the most voted
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			questionId		path		string	true	"the question ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiQuestion}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions/{questionId} [get]
//	@Router			/teams/{teamId}/wiki/questions/{questionId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions/{questionId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions/{questionId} [get]
//	@Router			/organizations/{orgId}/wiki/questions/{questionId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions/{questionId} [get]
func (s *Service) handleGetWikiQuestion(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName, "questionId")
		if !ok {
			return
		}
		question, err := s.WikiDataSvc.GetQuestion(r.Context(), target.wikiID, target.ids[0], target.userID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki question", err)
			return
		}

		web.Success(w, http.StatusOK, question, nil)
	}
}

// handleWikiQuestionCreate asks a question in a wiki
//
//	@Summary		Ask Wiki Question
//	@Description	asks a question with a title, rich text and labels of the wiki, which may name the page it is about.
//	@Description	The asker is told of the answers, and those mentioned of the question. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			question		body		wikiQuestionRequestBody	true	"the question"
//	@Success		200				{object}	http.standardJsonResponse{data=wikiQuestionCreated}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions [post]
//	@Router			/teams/{teamId}/wiki/questions [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions [post]
//	@Router			/organizations/{orgId}/wiki/questions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions [post]
func (s *Service) handleWikiQuestionCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName)
		if !ok {
			return
		}
		var body wikiQuestionRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}
		input := body.input()
		if err := input.Normalize(); err != nil {
			s.wikiFailure(w, r, "validate wiki question", err)
			return
		}

		id, err := s.WikiDataSvc.CreateQuestion(r.Context(), target.wikiID, target.userID, input)
		if err != nil {
			s.wikiFailure(w, r, "create wiki question", err)
			return
		}

		web.Success(w, http.StatusOK, wikiQuestionCreated{ID: id}, nil)
	}
}

// handleWikiQuestionUpdate edits a question of a wiki
//
//	@Summary		Update Wiki Question
//	@Description	changes a question's title, text, page and labels, for its asker, an admin of the wiki's owner or one who
//	@Description	can change the page it is about. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			questionId		path		string					true	"the question ID"
//	@Param			question		body		wikiQuestionRequestBody	true	"the question"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions/{questionId} [put]
//	@Router			/teams/{teamId}/wiki/questions/{questionId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions/{questionId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions/{questionId} [put]
//	@Router			/organizations/{orgId}/wiki/questions/{questionId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions/{questionId} [put]
func (s *Service) handleWikiQuestionUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName, "questionId")
		if !ok {
			return
		}
		var body wikiQuestionRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}
		input := body.input()
		if err := input.Normalize(); err != nil {
			s.wikiFailure(w, r, "validate wiki question", err)
			return
		}

		s.wikiCommentDone(w, r, "update wiki question",
			s.WikiDataSvc.UpdateQuestion(r.Context(), target.wikiID, target.ids[0], target.userID, target.access.admin, input))
	}
}

// handleWikiQuestionDelete deletes a question of a wiki
//
//	@Summary		Delete Wiki Question
//	@Description	removes a question and its answers, for its asker or an admin of the wiki's owner. Viewers can't.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			questionId		path		string	true	"the question ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions/{questionId} [delete]
//	@Router			/teams/{teamId}/wiki/questions/{questionId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions/{questionId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions/{questionId} [delete]
//	@Router			/organizations/{orgId}/wiki/questions/{questionId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions/{questionId} [delete]
func (s *Service) handleWikiQuestionDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName, "questionId")
		if !ok {
			return
		}

		s.wikiCommentDone(w, r, "delete wiki question",
			s.WikiDataSvc.DeleteQuestion(r.Context(), target.wikiID, target.ids[0], target.userID, target.access.admin))
	}
}

// handleWikiQuestionClosed closes a question of a wiki to more answers, or opens it again
//
//	@Summary		Close Wiki Question
//	@Description	closes a question to more answers, or opens it again, for its asker, an admin of the wiki's owner or one
//	@Description	who can change the page it is about. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			questionId		path		string							true	"the question ID"
//	@Param			closed			body		wikiQuestionClosedRequestBody	true	"whether it is closed"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions/{questionId}/closed [put]
//	@Router			/teams/{teamId}/wiki/questions/{questionId}/closed [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions/{questionId}/closed [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions/{questionId}/closed [put]
//	@Router			/organizations/{orgId}/wiki/questions/{questionId}/closed [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions/{questionId}/closed [put]
func (s *Service) handleWikiQuestionClosed(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName, "questionId")
		if !ok {
			return
		}
		var body wikiQuestionClosedRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "close wiki question",
			s.WikiDataSvc.SetQuestionClosed(r.Context(), target.wikiID, target.ids[0], target.userID, target.access.admin,
				body.Closed))
	}
}

// handleWikiQuestionAccept chooses the answer of a question of a wiki
//
//	@Summary		Accept Wiki Answer
//	@Description	chooses the answer to a question, or with no answerId takes the choice back, for its asker, an admin of
//	@Description	the wiki's owner or one who can change the page it is about. Who wrote the answer is told. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			questionId		path		string							true	"the question ID"
//	@Param			accepted		body		wikiQuestionAcceptRequestBody	true	"the answer"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions/{questionId}/accepted [put]
//	@Router			/teams/{teamId}/wiki/questions/{questionId}/accepted [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions/{questionId}/accepted [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions/{questionId}/accepted [put]
//	@Router			/organizations/{orgId}/wiki/questions/{questionId}/accepted [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions/{questionId}/accepted [put]
func (s *Service) handleWikiQuestionAccept(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName, "questionId")
		if !ok {
			return
		}
		var body wikiQuestionAcceptRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "accept wiki answer",
			s.WikiDataSvc.AcceptAnswer(r.Context(), target.wikiID, target.ids[0], body.AnswerID, target.userID,
				target.access.admin))
	}
}

// handleWikiAnswerCreate answers a question of a wiki
//
//	@Summary		Answer Wiki Question
//	@Description	answers a question that isn't closed with rich text. The asker, those who answered and watch, and those
//	@Description	mentioned are told. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			questionId		path		string					true	"the question ID"
//	@Param			answer			body		wikiAnswerRequestBody	true	"the answer"
//	@Success		200				{object}	http.standardJsonResponse{data=wikiAnswerCreated}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions/{questionId}/answers [post]
//	@Router			/teams/{teamId}/wiki/questions/{questionId}/answers [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions/{questionId}/answers [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions/{questionId}/answers [post]
//	@Router			/organizations/{orgId}/wiki/questions/{questionId}/answers [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions/{questionId}/answers [post]
func (s *Service) handleWikiAnswerCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName, "questionId")
		if !ok {
			return
		}
		var body wikiAnswerRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		id, err := s.WikiDataSvc.AddAnswer(r.Context(), target.wikiID, target.ids[0], target.userID, body.BodyHTML)
		if err != nil {
			s.wikiFailure(w, r, "create wiki answer", err)
			return
		}

		web.Success(w, http.StatusOK, wikiAnswerCreated{ID: id}, nil)
	}
}

// handleWikiAnswerUpdate edits an answer to a question of a wiki
//
//	@Summary		Update Wiki Answer
//	@Description	changes an answer, for who wrote it or an admin of the wiki's owner. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			questionId		path		string					true	"the question ID"
//	@Param			answerId		path		string					true	"the answer ID"
//	@Param			answer			body		wikiAnswerRequestBody	true	"the answer"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions/{questionId}/answers/{answerId} [put]
//	@Router			/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId} [put]
//	@Router			/organizations/{orgId}/wiki/questions/{questionId}/answers/{answerId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions/{questionId}/answers/{answerId} [put]
func (s *Service) handleWikiAnswerUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName, "questionId", "answerId")
		if !ok {
			return
		}
		var body wikiAnswerRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "update wiki answer",
			s.WikiDataSvc.EditAnswer(r.Context(), target.wikiID, target.ids[1], target.userID, target.access.admin,
				body.BodyHTML))
	}
}

// handleWikiAnswerDelete deletes an answer to a question of a wiki
//
//	@Summary		Delete Wiki Answer
//	@Description	removes an answer, for who wrote it or an admin of the wiki's owner. Viewers can't.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			questionId		path		string	true	"the question ID"
//	@Param			answerId		path		string	true	"the answer ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions/{questionId}/answers/{answerId} [delete]
//	@Router			/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId} [delete]
//	@Router			/organizations/{orgId}/wiki/questions/{questionId}/answers/{answerId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions/{questionId}/answers/{answerId} [delete]
func (s *Service) handleWikiAnswerDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName, "questionId", "answerId")
		if !ok {
			return
		}

		s.wikiCommentDone(w, r, "delete wiki answer",
			s.WikiDataSvc.DeleteAnswer(r.Context(), target.wikiID, target.ids[1], target.userID, target.access.admin))
	}
}

// handleWikiAnswerVote votes an answer up, or takes the vote back
//
//	@Summary		Vote Wiki Answer
//	@Description	votes an answer up for the person, or takes their vote back. An answer can't be voted up by who wrote it.
//	@Description	Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string						false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string						false	"the department ID, for a department's wiki"
//	@Param			questionId		path		string						true	"the question ID"
//	@Param			answerId		path		string						true	"the answer ID"
//	@Param			vote			body		wikiAnswerVoteRequestBody	true	"whether it is voted up"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions/{questionId}/answers/{answerId}/vote [put]
//	@Router			/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId}/vote [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId}/vote [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId}/vote [put]
//	@Router			/organizations/{orgId}/wiki/questions/{questionId}/answers/{answerId}/vote [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions/{questionId}/answers/{answerId}/vote [put]
func (s *Service) handleWikiAnswerVote(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName, "questionId", "answerId")
		if !ok {
			return
		}
		var body wikiAnswerVoteRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "vote wiki answer",
			s.WikiDataSvc.VoteAnswer(r.Context(), target.wikiID, target.ids[1], target.userID, body.Voted))
	}
}

// handleWikiAnswerPromote makes an accepted answer a wiki page
//
//	@Summary		Promote Wiki Answer
//	@Description	makes the accepted answer of a question a new wiki page, under a page or at the top, or adds it to the end
//	@Description	of a page with the question as its heading. The person must be able to change the page it goes in.
//	@Description	Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			questionId		path		string							true	"the question ID"
//	@Param			answerId		path		string							true	"the answer ID"
//	@Param			target			body		wikiAnswerPromoteRequestBody	true	"where it goes"
//	@Success		200				{object}	http.standardJsonResponse{data=wikiAnswerPromoted}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/questions/{questionId}/answers/{answerId}/promote [post]
//	@Router			/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId}/promote [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId}/promote [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/questions/{questionId}/answers/{answerId}/promote [post]
//	@Router			/organizations/{orgId}/wiki/questions/{questionId}/answers/{answerId}/promote [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/questions/{questionId}/answers/{answerId}/promote [post]
func (s *Service) handleWikiAnswerPromote(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiQuestionRequest(w, r, pathName, "questionId", "answerId")
		if !ok {
			return
		}
		var body wikiAnswerPromoteRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}
		body.Title = strings.TrimSpace(body.Title)

		pageID, err := s.WikiDataSvc.PromoteAnswer(r.Context(), target.wikiID, target.ids[0], target.ids[1], target.userID,
			thunderdome.WikiPromoteTarget{PageID: body.PageID, ParentID: body.ParentID, Title: body.Title})
		if err != nil {
			s.wikiFailure(w, r, "promote wiki answer", err)
			return
		}

		web.Success(w, http.StatusOK, wikiAnswerPromoted{PageID: pageID}, nil)
	}
}

// handleUserWikiQuestionWatch starts or stops a user being told of the answers to a wiki question
//
//	@Summary		Watch Wiki Question
//	@Description	starts the user being told of the answers to a question, which they can read. DELETE stops it. Those who
//	@Description	ask or answer a question start watching it, unless they turned that off in their notification settings.
//	@Description	Viewers can.
//	@Tags			wiki
//	@Produce		json
//	@Param			userId		path		string	true	"the user ID"
//	@Param			questionId	path		string	true	"the question ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/wiki-question-watches/{questionId} [put]
//	@Router			/users/{userId}/wiki-question-watches/{questionId} [delete]
func (s *Service) handleUserWikiQuestionWatch(watching bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId", "questionId")
		if !ok {
			return
		}

		err := s.WikiDataSvc.SetQuestionWatch(r.Context(), ids[0], s.favoriteViewer(r, ids[0]), ids[1], watching)
		if err != nil {
			s.wikiFailure(w, r, "set wiki question watch", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
