package wikiapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const testQuestionID = "11111111-1111-4111-8111-111111111111"

const testAnswerID = "22222222-2222-4222-8222-222222222222"

type wikiQuestionStub struct {
	WikiDataSvc
	calls  []string
	err    error
	params thunderdome.WikiQuestionParams
	input  thunderdome.WikiQuestionInput
	admin  bool
	vote   bool
	answer string
	target thunderdome.WikiPromoteTarget
}

func (s *wikiQuestionStub) EnsureWiki(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiQuestionStub) ListQuestions(_ context.Context, _ string, _ string, params thunderdome.WikiQuestionParams,
) ([]*thunderdome.WikiQuestionSummary, int, error) {
	s.params = params
	return []*thunderdome.WikiQuestionSummary{{ID: testQuestionID, Title: "How?"}}, 1, s.err
}

func (s *wikiQuestionStub) GetQuestion(context.Context, string, string, string) (*thunderdome.WikiQuestion, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &thunderdome.WikiQuestion{WikiQuestionSummary: thunderdome.WikiQuestionSummary{ID: testQuestionID, Title: "How?"},
		Answers: []*thunderdome.WikiAnswer{{ID: testAnswerID}}}, nil
}

func (s *wikiQuestionStub) CreateQuestion(_ context.Context, _ string, _ string, input thunderdome.WikiQuestionInput,
) (string, error) {
	s.calls, s.input = append(s.calls, "ask"), input
	return testQuestionID, s.err
}

func (s *wikiQuestionStub) UpdateQuestion(_ context.Context, _ string, _ string, _ string, admin bool,
	input thunderdome.WikiQuestionInput,
) error {
	s.calls, s.input, s.admin = append(s.calls, "update"), input, admin
	return s.err
}

func (s *wikiQuestionStub) DeleteQuestion(_ context.Context, _ string, _ string, _ string, admin bool) error {
	s.calls, s.admin = append(s.calls, "delete"), admin
	return s.err
}

func (s *wikiQuestionStub) SetQuestionClosed(_ context.Context, _ string, _ string, _ string, _ bool, closed bool) error {
	s.calls = append(s.calls, "close")
	s.vote = closed
	return s.err
}

func (s *wikiQuestionStub) AddAnswer(_ context.Context, _ string, _ string, _ string, html string) (string, error) {
	s.calls, s.answer = append(s.calls, "answer"), html
	return testAnswerID, s.err
}

func (s *wikiQuestionStub) EditAnswer(_ context.Context, _ string, _ string, _ string, admin bool, html string) error {
	s.calls, s.admin, s.answer = append(s.calls, "edit"), admin, html
	return s.err
}

func (s *wikiQuestionStub) DeleteAnswer(_ context.Context, _ string, _ string, _ string, admin bool) error {
	s.calls, s.admin = append(s.calls, "remove"), admin
	return s.err
}

func (s *wikiQuestionStub) VoteAnswer(_ context.Context, _ string, _ string, _ string, vote bool) error {
	s.calls, s.vote = append(s.calls, "vote"), vote
	return s.err
}

func (s *wikiQuestionStub) AcceptAnswer(_ context.Context, _ string, _ string, answerID string, _ string, _ bool) error {
	s.calls, s.answer = append(s.calls, "accept"), answerID
	return s.err
}

func (s *wikiQuestionStub) PromoteAnswer(_ context.Context, _ string, _ string, _ string, _ string,
	target thunderdome.WikiPromoteTarget,
) (string, error) {
	s.calls, s.target = append(s.calls, "promote"), target
	return "page", s.err
}

func (s *wikiQuestionStub) SetQuestionWatch(_ context.Context, _ string, _ string, _ string, watching bool) error {
	s.calls, s.vote = append(s.calls, "watch"), watching
	return s.err
}

func TestWikiQuestionHandlers(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "questionId": testQuestionID, "answerId": testAnswerID}
	serve := func(stub *wikiQuestionStub, handler func(*Service) http.HandlerFunc, method, body, role string) (int, string) {
		rec := serveProject(handler(wikiServiceWith(stub)), method, body, "REGISTERED", role, path)
		return rec.Code, rec.Body.String()
	}
	handler := func(make func(*Service, string) http.HandlerFunc) func(*Service) http.HandlerFunc {
		return func(s *Service) http.HandlerFunc { return make(s, "projectId") }
	}
	list := handler((*Service).handleGetWikiQuestions)
	get := handler((*Service).handleGetWikiQuestion)
	ask := handler((*Service).handleWikiQuestionCreate)
	update := handler((*Service).handleWikiQuestionUpdate)
	remove := handler((*Service).handleWikiQuestionDelete)
	closed := handler((*Service).handleWikiQuestionClosed)
	accept := handler((*Service).handleWikiQuestionAccept)
	answer := handler((*Service).handleWikiAnswerCreate)
	edit := handler((*Service).handleWikiAnswerUpdate)
	removeAnswer := handler((*Service).handleWikiAnswerDelete)
	vote := handler((*Service).handleWikiAnswerVote)
	promote := handler((*Service).handleWikiAnswerPromote)

	t.Run("anyone who reads the wiki lists and opens its questions", func(t *testing.T) {
		stub := &wikiQuestionStub{}
		code, body := serve(stub, list, http.MethodGet, "", "VIEWER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"title":"How?"`)
		code, body = serve(stub, get, http.MethodGet, "", "VIEWER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, testAnswerID)
		code, _ = serve(&wikiQuestionStub{err: thunderdome.ErrWikiQuestionNotFound}, get, http.MethodGet, "", "MEMBER")
		assert.Equal(t, http.StatusNotFound, code)
	})

	t.Run("the list reads its filter and search, and tells a bad one", func(t *testing.T) {
		stub := &wikiQuestionStub{}
		rec := serveProject(list(wikiServiceWith(stub)), http.MethodGet, "", "REGISTERED", "MEMBER", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, stub.params.Filter)

		for _, tt := range []struct {
			query string
			want  int
		}{
			{"?filter=mine", http.StatusOK}, {"?filter=unanswered&q=%23ops+deploy", http.StatusOK},
			{"?filter=nope", http.StatusBadRequest}, {"?pageId=x", http.StatusBadRequest},
		} {
			stub = &wikiQuestionStub{}
			rec = serveProjectQuery(list(wikiServiceWith(stub)), tt.query, "REGISTERED", "MEMBER", path)
			assert.Equal(t, tt.want, rec.Code, tt.query)
		}
		stub = &wikiQuestionStub{}
		serveProjectQuery(list(wikiServiceWith(stub)), "?filter=unanswered&q=%23ops+deploy", "REGISTERED", "MEMBER", path)
		assert.Equal(t, "unanswered", stub.params.Filter)
		assert.Equal(t, "#ops deploy", stub.params.Search)
	})

	t.Run("a question is asked by those who can write, and checked", func(t *testing.T) {
		stub := &wikiQuestionStub{}
		code, _ := serve(stub, ask, http.MethodPost, `{"title":"How?"}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		for _, bad := range []string{`{}`, `{"title":"  "}`, `{"title":"How?","pageId":"x"}`, `{"title":"How?","labelIds":["x"]}`} {
			code, _ = serve(stub, ask, http.MethodPost, bad, "MEMBER")
			assert.Equal(t, http.StatusBadRequest, code, bad)
		}
		assert.Empty(t, stub.calls)

		code, body := serve(stub, ask, http.MethodPost,
			`{"title":" How? ","bodyHtml":"<p>x</p>","pageId":"`+testPageID+`","labelIds":["`+testAnswerID+`"]}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, testQuestionID)
		assert.Equal(t, "How?", stub.input.Title)
		assert.Equal(t, testPageID, stub.input.PageID)
		assert.Equal(t, []string{testAnswerID}, stub.input.LabelIDs)

		code, _ = serve(&wikiQuestionStub{err: thunderdome.ErrWikiQuestionFull}, ask, http.MethodPost, `{"title":"How?"}`, "MEMBER")
		assert.Equal(t, http.StatusConflict, code)
		code, _ = serve(&wikiQuestionStub{err: thunderdome.ErrWikiQuestionInvalid}, ask, http.MethodPost, `{"title":"How?"}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
	})

	t.Run("a question is changed and deleted, an admin as one who moderates", func(t *testing.T) {
		stub := &wikiQuestionStub{}
		code, _ := serve(stub, update, http.MethodPut, `{"title":"Why?"}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.False(t, stub.admin)
		code, _ = serve(stub, update, http.MethodPut, `{"title":"Why?"}`, "ADMIN")
		assert.Equal(t, http.StatusOK, code)
		assert.True(t, stub.admin)
		code, _ = serve(stub, remove, http.MethodDelete, "", "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = serve(stub, remove, http.MethodDelete, "", "ADMIN")
		assert.Equal(t, http.StatusOK, code)

		code, _ = serve(&wikiQuestionStub{err: thunderdome.ErrWikiQuestionForbidden}, remove, http.MethodDelete, "", "MEMBER")
		assert.Equal(t, http.StatusForbidden, code)
	})

	t.Run("a question is closed, and an answer chosen or taken back", func(t *testing.T) {
		stub := &wikiQuestionStub{}
		code, _ := serve(stub, closed, http.MethodPut, `{"closed":true}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.True(t, stub.vote)
		code, _ = serve(stub, accept, http.MethodPut, `{"answerId":"`+testAnswerID+`"}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, testAnswerID, stub.answer)
		code, _ = serve(stub, accept, http.MethodPut, `{}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Empty(t, stub.answer, "no answer takes the choice back")
		code, _ = serve(stub, accept, http.MethodPut, `{"answerId":"x"}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		code, _ = serve(stub, accept, http.MethodPut, `{}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
	})

	t.Run("an answer is written, changed, removed and voted for by those who can write", func(t *testing.T) {
		stub := &wikiQuestionStub{}
		code, _ := serve(stub, answer, http.MethodPost, `{"bodyHtml":"<p>Like so</p>"}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = serve(stub, answer, http.MethodPost, `{}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		code, body := serve(stub, answer, http.MethodPost, `{"bodyHtml":"<p>Like so</p>"}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, testAnswerID)
		code, _ = serve(&wikiQuestionStub{err: thunderdome.ErrWikiQuestionClosed}, answer, http.MethodPost,
			`{"bodyHtml":"<p>Late</p>"}`, "MEMBER")
		assert.Equal(t, http.StatusConflict, code)

		code, _ = serve(stub, edit, http.MethodPut, `{"bodyHtml":"<p>Better</p>"}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, "<p>Better</p>", stub.answer)
		code, _ = serve(stub, removeAnswer, http.MethodDelete, "", "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		code, _ = serve(&wikiQuestionStub{err: thunderdome.ErrWikiAnswerNotFound}, removeAnswer, http.MethodDelete, "", "MEMBER")
		assert.Equal(t, http.StatusNotFound, code)

		code, _ = serve(stub, vote, http.MethodPut, `{"voted":true}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.True(t, stub.vote)
		code, _ = serve(&wikiQuestionStub{err: thunderdome.ErrWikiAnswerOwnVote}, vote, http.MethodPut, `{"voted":true}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		code, _ = serve(stub, vote, http.MethodPut, `{"voted":true}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
	})

	t.Run("an accepted answer is promoted to a page", func(t *testing.T) {
		stub := &wikiQuestionStub{}
		code, _ := serve(stub, promote, http.MethodPost, `{"title":"Runbook"}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = serve(stub, promote, http.MethodPost, `{"pageId":"x"}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		code, body := serve(stub, promote, http.MethodPost, `{"parentId":"`+testPageID+`","title":" Runbook "}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"pageId":"page"`)
		assert.Equal(t, thunderdome.WikiPromoteTarget{ParentID: testPageID, Title: "Runbook"}, stub.target)
		code, _ = serve(&wikiQuestionStub{err: thunderdome.ErrWikiQuestionInvalid}, promote, http.MethodPost, `{}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		code, _ = serve(&wikiQuestionStub{err: thunderdome.ErrWikiPageForbidden}, promote, http.MethodPost, `{}`, "MEMBER")
		assert.Equal(t, http.StatusForbidden, code)
	})
}

// serveProjectQuery is serveProject for a GET with a query string
func serveProjectQuery(h http.HandlerFunc, query string, userType string, role string, path map[string]string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/"+query, nil)
	for name, value := range path {
		req.SetPathValue(name, value)
	}
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, userType)
	ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, role)
	rec := httptest.NewRecorder()
	h(rec, req.WithContext(ctx))

	return rec
}
