package adminapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const publicLinkID = "7d444840-9dc0-11d1-b245-5ffdce74fad2"

type publicLinkStub struct {
	PublicLinkDataSvc
	err          error
	filter       thunderdome.PublicLinkFilter
	listed       bool
	locked       []string
	unlocked     []string
	limit, count int
	items        []*thunderdome.PublicLink
}

func (s *publicLinkStub) ListPublicLinks(_ context.Context, filter thunderdome.PublicLinkFilter, limit int, _ int,
) ([]*thunderdome.PublicLink, int, error) {
	s.filter, s.limit, s.listed = filter, limit, true

	return s.items, s.count, s.err
}

func (s *publicLinkStub) LockPublicLink(_ context.Context, linkType string, id string, adminID string,
	reason string,
) error {
	s.locked = []string{linkType, id, adminID, reason}

	return s.err
}

func (s *publicLinkStub) UnlockPublicLink(_ context.Context, linkType string, id string) error {
	s.unlocked = []string{linkType, id}

	return s.err
}

type publicLinkNotifyStub struct {
	NotificationDataSvc
	told []string
}

func (s *publicLinkNotifyStub) NotifyPublicLinkLocked(_ context.Context, linkType string, id string, actorID string,
) (*thunderdome.PublicLinkNotice, error) {
	s.told = []string{linkType, id, actorID}

	return &thunderdome.PublicLinkNotice{Name: "Plan"}, nil
}

func publicLinkRequest(method string, target string, body string, linkType string, id string) *http.Request {
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
	req := httptest.NewRequestWithContext(ctx, method, target, strings.NewReader(body))
	req.SetPathValue("linkType", linkType)
	req.SetPathValue("linkId", id)

	return req
}

func TestHandleListPublicLinks(t *testing.T) {
	yes := true
	tests := []struct {
		name   string
		target string
		code   int
		filter thunderdome.PublicLinkFilter
	}{
		{name: "everything", target: "/", code: http.StatusOK},
		{name: "filtered", target: "/?type=wiki_page&locked=true&search=+hand+", code: http.StatusOK,
			filter: thunderdome.PublicLinkFilter{Type: thunderdome.PublicLinkWikiPage, Locked: &yes, Search: "hand"}},
		{name: "no such type", target: "/?type=retro", code: http.StatusBadRequest},
		{name: "bad locked", target: "/?locked=maybe", code: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &publicLinkStub{}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), PublicLinkDataSvc: data}
			rec := httptest.NewRecorder()

			s.handleListPublicLinks()(rec, publicLinkRequest(http.MethodGet, tt.target, "", "", ""))

			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, tt.code == http.StatusOK, data.listed)
			assert.Equal(t, tt.filter, data.filter)
		})
	}
}

func TestHandlePublicLinkLock(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name     string
		linkType string
		id       string
		body     string
		err      error
		code     int
	}{
		{name: "locked", linkType: "roadmap", id: publicLinkID, body: `{"reason":" abuse "}`, code: http.StatusOK},
		{name: "no reason", linkType: "roadmap", id: publicLinkID, body: `{"reason":" "}`, code: http.StatusBadRequest},
		{name: "reason too long", linkType: "roadmap", id: publicLinkID,
			body: `{"reason":"` + strings.Repeat("a", thunderdome.ShareLockReasonMaxLength+1) + `"}`,
			code: http.StatusBadRequest},
		{name: "no such type", linkType: "retro", id: publicLinkID, body: `{"reason":"abuse"}`,
			code: http.StatusBadRequest},
		{name: "bad id", linkType: "roadmap", id: "x", body: `{"reason":"abuse"}`, code: http.StatusBadRequest},
		{name: "nothing to lock", linkType: "roadmap", id: publicLinkID, body: `{"reason":"abuse"}`,
			err: thunderdome.ErrPublicLinkNotFound, code: http.StatusNotFound},
		{name: "failure", linkType: "roadmap", id: publicLinkID, body: `{"reason":"abuse"}`, err: errors.New("nope"),
			code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, told := &publicLinkStub{err: tt.err}, &publicLinkNotifyStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), PublicLinkDataSvc: data, NotificationDataSvc: told}
			rec := httptest.NewRecorder()

			s.handlePublicLinkLock()(rec, publicLinkRequest(http.MethodPut, "/", tt.body, tt.linkType, tt.id))

			assert.Equal(t, tt.code, rec.Code)
			if tt.code != http.StatusOK {
				assert.Empty(t, told.told)
				return
			}
			require.Equal(t, []string{"roadmap", publicLinkID, ownerUserID, "abuse"}, data.locked)
			assert.Equal(t, []string{"roadmap", publicLinkID, ownerUserID}, told.told)
		})
	}
}

func TestHandlePublicLinkUnlock(t *testing.T) {
	validate = validator.New()
	data := &publicLinkStub{}
	s := &Service{Logger: otelzap.New(zap.NewNop()), PublicLinkDataSvc: data}
	rec := httptest.NewRecorder()

	s.handlePublicLinkUnlock()(rec, publicLinkRequest(http.MethodDelete, "/", "", "storyboard", publicLinkID))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, []string{"storyboard", publicLinkID}, data.unlocked)
}

func TestFeedbackPortalPublicLinks(t *testing.T) {
	validate = validator.New()

	t.Run("can be filtered and locked", func(t *testing.T) {
		data, told := &publicLinkStub{}, &publicLinkNotifyStub{}
		s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), PublicLinkDataSvc: data,
			NotificationDataSvc: told}

		rec := httptest.NewRecorder()
		s.handleListPublicLinks()(rec, publicLinkRequest(http.MethodGet, "/?type=feedback_portal", "", "", ""))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, thunderdome.PublicLinkFeedbackPortal, data.filter.Type)

		rec = httptest.NewRecorder()
		s.handlePublicLinkLock()(rec,
			publicLinkRequest(http.MethodPut, "/", `{"reason":"spam"}`, "feedback_portal", publicLinkID))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, []string{"feedback_portal", publicLinkID, ownerUserID}, told.told)
	})

	t.Run("need sign in when the instance says so", func(t *testing.T) {
		data := &publicLinkStub{items: []*thunderdome.PublicLink{{Portal: &thunderdome.PublicLinkPortal{}}, {}}}
		s := &Service{Config: &Config{FeedbackRequireLogin: true}, Logger: otelzap.New(zap.NewNop()),
			PublicLinkDataSvc: data}
		rec := httptest.NewRecorder()

		s.handleListPublicLinks()(rec, publicLinkRequest(http.MethodGet, "/", "", "", ""))

		assert.Contains(t, rec.Body.String(), `"requireLogin":true`)
	})
}
