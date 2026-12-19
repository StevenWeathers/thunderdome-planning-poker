package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemSkillStub struct {
	WorkItemDataSvc
	err       error
	patch     thunderdome.ItemPatch
	viewer    string
	admin     bool
	projectID string
}

func (s *itemSkillStub) GetProjectItemSkillCatalog(_ context.Context, projectID string,
) (*thunderdome.ItemSkillCatalog, error) {
	s.projectID = projectID
	return &thunderdome.ItemSkillCatalog{Enabled: true, Skills: []*thunderdome.ItemSkill{{Name: "Go"}}}, s.err
}

func (s *itemSkillStub) GetItemSkillHolders(_ context.Context, _ string, _ string, viewerID string, admin bool,
) ([]*thunderdome.ItemSkillHolder, error) {
	s.viewer, s.admin = viewerID, admin
	return []*thunderdome.ItemSkillHolder{{Level: "expert"}}, s.err
}

func (s *itemSkillStub) GetSprintSkillGaps(_ context.Context, _ string, sprintID string, viewerID string,
	_ bool,
) (*thunderdome.SkillGaps, error) {
	s.projectID, s.viewer = sprintID, viewerID
	return &thunderdome.SkillGaps{Enabled: true}, s.err
}

func (s *itemSkillStub) GetReleaseSkillGaps(_ context.Context, _ string, releaseID string, viewerID string,
	_ bool,
) (*thunderdome.SkillGaps, error) {
	s.projectID, s.viewer = releaseID, viewerID
	return &thunderdome.SkillGaps{Enabled: true}, s.err
}

func (s *itemSkillStub) PatchItem(_ context.Context, _ string, _ string, patch thunderdome.ItemPatch,
) (*thunderdome.Item, error) {
	s.patch = patch
	return &thunderdome.Item{}, s.err
}

func TestItemSkillHandlers(t *testing.T) {
	validate = validator.New()
	const skillID = "3f8fad5b-d9cb-469f-a165-70867728950e"

	call := func(stub *itemSkillStub, handler func(*Service) http.HandlerFunc, method, body string,
	) *httptest.ResponseRecorder {
		s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
		req := sessionRequest(method, body, thunderdome.RegisteredUserType)
		req.SetPathValue("projectId", sessionTestProject)
		req.SetPathValue("itemId", sessionTestActionID)
		req.SetPathValue("sprintId", sessionTestActionID)
		req.SetPathValue("releaseId", sessionTestActionID)
		rec := httptest.NewRecorder()
		handler(s)(rec, req)
		return rec
	}

	t.Run("the choices of a project", func(t *testing.T) {
		stub := &itemSkillStub{}
		rec := call(stub, (*Service).handleGetProjectItemSkills, http.MethodGet, "")
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, sessionTestProject, stub.projectID)
		assert.Contains(t, rec.Body.String(), `"enabled":true`)
	})

	t.Run("skill gaps of a sprint and a release", func(t *testing.T) {
		for _, handler := range []func(*Service) http.HandlerFunc{
			(*Service).handleGetProjectSprintSkillGaps, (*Service).handleGetProjectReleaseSkillGaps,
		} {
			stub := &itemSkillStub{}
			rec := call(stub, handler, http.MethodGet, "")
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, sessionTestActionID, stub.projectID)
			assert.Equal(t, sessionTestUser, stub.viewer)
		}

		missing := call(&itemSkillStub{err: thunderdome.ErrSprintNotFound},
			(*Service).handleGetProjectSprintSkillGaps, http.MethodGet, "")
		assert.Equal(t, http.StatusNotFound, missing.Code)
	})

	t.Run("holders are read as the person asking may see them", func(t *testing.T) {
		stub := &itemSkillStub{}
		rec := call(stub, (*Service).handleGetItemSkillHolders, http.MethodGet, "")
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, sessionTestUser, stub.viewer)
		assert.False(t, stub.admin)

		missing := call(&itemSkillStub{err: thunderdome.ErrItemNotFound},
			(*Service).handleGetItemSkillHolders, http.MethodGet, "")
		assert.Equal(t, http.StatusNotFound, missing.Code)
	})

	t.Run("a patch carries the skills, leaving them out keeps them", func(t *testing.T) {
		stub := &itemSkillStub{}
		rec := call(stub, (*Service).handleProjectItemPatch, http.MethodPatch, `{"skillIds":["`+skillID+`"]}`)
		assert.Equal(t, http.StatusOK, rec.Code)
		require.NotNil(t, stub.patch.SkillIDs)
		assert.Equal(t, []string{skillID}, *stub.patch.SkillIDs)

		call(stub, (*Service).handleProjectItemPatch, http.MethodPatch, `{"title":"New"}`)
		assert.Nil(t, stub.patch.SkillIDs)
	})

	t.Run("a skill that isn't an ID or isn't offered is a bad request", func(t *testing.T) {
		rec := call(&itemSkillStub{}, (*Service).handleProjectItemPatch, http.MethodPatch, `{"skillIds":["go"]}`)
		assert.Equal(t, http.StatusBadRequest, rec.Code)

		refused := call(&itemSkillStub{err: thunderdome.ErrItemSkillInvalid},
			(*Service).handleProjectItemPatch, http.MethodPatch, `{"skillIds":["`+skillID+`"]}`)
		assert.Equal(t, http.StatusBadRequest, refused.Code)
		assert.True(t, strings.Contains(refused.Body.String(), "ITEM_SKILL_INVALID"))
	})
}
