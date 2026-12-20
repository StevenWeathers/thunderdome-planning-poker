package wikiapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiLabelStub struct {
	WikiDataSvc
	calls    []string
	err      error
	labels   []string
	owner    string
	reviewBy string
}

func (s *wikiLabelStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiLabelStub) EnsureWiki(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiLabelStub) ListLabels(context.Context, string) ([]*thunderdome.WikiLabel, error) {
	return []*thunderdome.WikiLabel{{ID: "l1", Name: "Ops", Pages: 2}}, s.err
}

func (s *wikiLabelStub) CreateLabel(_ context.Context, _ string, name string) (*thunderdome.WikiLabel, error) {
	s.calls = append(s.calls, "create:"+name)
	return &thunderdome.WikiLabel{ID: "l1", Name: name}, s.err
}

func (s *wikiLabelStub) RenameLabel(_ context.Context, _ string, id string, name string) error {
	s.calls = append(s.calls, "rename:"+id+":"+name)
	return s.err
}

func (s *wikiLabelStub) DeleteLabel(_ context.Context, _ string, id string) error {
	s.calls = append(s.calls, "delete:"+id)
	return s.err
}

func (s *wikiLabelStub) SetPageLabels(_ context.Context, _ string, _ string, ids []string) error {
	s.calls, s.labels = append(s.calls, "labels"), ids
	return s.err
}

func (s *wikiLabelStub) SetPageOwner(_ context.Context, _ string, _ string, owner string) error {
	s.calls, s.owner = append(s.calls, "owner"), owner
	return s.err
}

func (s *wikiLabelStub) SetPageReviewDate(_ context.Context, _ string, _ string, date string) error {
	s.calls, s.reviewBy = append(s.calls, "review"), date
	return s.err
}

func TestWikiLabelHandlers(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID, "labelId": testEntityID}
	serve := func(stub *wikiLabelStub, handler func(*Service) http.HandlerFunc, method, body, role string) (int, string) {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		rec := serveProject(handler(s), method, body, "REGISTERED", role, path)
		return rec.Code, rec.Body.String()
	}
	create := func(s *Service) http.HandlerFunc { return s.handleWikiLabelCreate("projectId") }
	rename := func(s *Service) http.HandlerFunc { return s.handleWikiLabelUpdate("projectId") }
	remove := func(s *Service) http.HandlerFunc { return s.handleWikiLabelDelete("projectId") }
	setLabels := func(s *Service) http.HandlerFunc { return s.handleWikiPageLabels("projectId") }
	setOwner := func(s *Service) http.HandlerFunc { return s.handleWikiPageOwner("projectId") }
	setReview := func(s *Service) http.HandlerFunc { return s.handleWikiPageReview("projectId") }

	t.Run("labels are listed to anyone who reads the wiki", func(t *testing.T) {
		code, body := serve(&wikiLabelStub{}, func(s *Service) http.HandlerFunc { return s.handleGetWikiLabels("projectId") },
			http.MethodGet, "", "VIEWER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"name":"Ops"`)
		assert.Contains(t, body, `"pages":2`)
	})

	t.Run("a label is made by those who can write, and its name is tidied", func(t *testing.T) {
		stub := &wikiLabelStub{}
		code, _ := serve(stub, create, http.MethodPost, `{"name":"Ops"}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = serve(stub, create, http.MethodPost, `{}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Empty(t, stub.calls)
		code, _ = serve(stub, create, http.MethodPost, `{"name":"  Ops  "}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, []string{"create:Ops"}, stub.calls)
	})

	t.Run("errors are told as they are", func(t *testing.T) {
		for err, want := range map[error]int{
			thunderdome.ErrWikiLabelExists:       http.StatusConflict,
			thunderdome.ErrWikiLabelsFull:        http.StatusConflict,
			thunderdome.ErrWikiLabelInvalid:      http.StatusBadRequest,
			thunderdome.ErrWikiLabelNotFound:     http.StatusNotFound,
			thunderdome.ErrWikiOwnerInvalid:      http.StatusBadRequest,
			thunderdome.ErrWikiReviewDateInvalid: http.StatusBadRequest,
		} {
			code, _ := serve(&wikiLabelStub{err: err}, create, http.MethodPost, `{"name":"x"}`, "MEMBER")
			assert.Equal(t, want, code, err.Error())
		}
	})

	t.Run("a label is made over and removed by the admins of the owner of the wiki", func(t *testing.T) {
		stub := &wikiLabelStub{}
		code, _ := serve(stub, rename, http.MethodPut, `{"name":"Platform"}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code, "the route holds back the rest, as for other admin routes")
		assert.Equal(t, []string{"rename:" + testEntityID + ":Platform"}, stub.calls)
		code, _ = serve(stub, remove, http.MethodDelete, "", "ADMIN")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, "delete:"+testEntityID, stub.calls[1])
	})

	t.Run("the labels of a page are set to a list of IDs, no more than ten", func(t *testing.T) {
		stub := &wikiLabelStub{}
		code, _ := serve(stub, setLabels, http.MethodPut, `{"labelIds":["`+testEntityID+`"]}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = serve(stub, setLabels, http.MethodPut, `{"labelIds":["nope"]}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		many := strings.Repeat(`"`+testEntityID+`",`, 10) + `"` + testEntityID + `"`
		code, _ = serve(stub, setLabels, http.MethodPut, `{"labelIds":[`+many+`]}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Empty(t, stub.calls)
		code, _ = serve(stub, setLabels, http.MethodPut, `{"labelIds":[]}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code, "none takes them all away")
		code, _ = serve(stub, setLabels, http.MethodPut, `{"labelIds":["`+testEntityID+`"]}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, []string{testEntityID}, stub.labels)
	})

	t.Run("a page is given to someone, by editors only", func(t *testing.T) {
		stub := &wikiLabelStub{}
		code, _ := serve(stub, setOwner, http.MethodPut, `{"ownerId":"`+testEntityID+`"}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = serve(stub, setOwner, http.MethodPut, `{"ownerId":"someone"}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Empty(t, stub.calls)
		code, _ = serve(stub, setOwner, http.MethodPut, `{"ownerId":"`+testEntityID+`"}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, testEntityID, stub.owner)
	})

	t.Run("the review date is a day, or none, set by editors only", func(t *testing.T) {
		stub := &wikiLabelStub{}
		code, _ := serve(stub, setReview, http.MethodPut, `{"reviewBy":"2027-03-31"}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		for _, bad := range []string{`"31/03/2027"`, `"2027-13-01"`, `"tomorrow"`} {
			code, _ = serve(stub, setReview, http.MethodPut, `{"reviewBy":`+bad+`}`, "MEMBER")
			assert.Equal(t, http.StatusBadRequest, code, bad)
		}
		assert.Empty(t, stub.calls)
		code, _ = serve(stub, setReview, http.MethodPut, `{"reviewBy":"2027-03-31"}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, "2027-03-31", stub.reviewBy)
		code, _ = serve(stub, setReview, http.MethodPut, `{"reviewBy":""}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Empty(t, stub.reviewBy, "empty takes the date away")
	})
}
