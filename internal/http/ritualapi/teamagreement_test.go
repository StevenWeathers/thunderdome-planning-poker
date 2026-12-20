package ritualapi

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

const agreementTeamID = "0f8fad5b-d9cb-469f-a165-70867728950e"

type agreementStub struct {
	AgreementDataSvc
	err           error
	userID        string
	in            *thunderdome.AgreementInput
	version       int
	settings      *thunderdome.AgreementSettings
	limit, offset int
}

func (s *agreementStub) AgreementGet(context.Context, string) (*thunderdome.TeamAgreement, error) {
	return &thunderdome.TeamAgreement{TeamID: agreementTeamID, Version: 7}, nil
}

func (s *agreementStub) AgreementVersions(_ context.Context, _ string, limit int, offset int,
) ([]*thunderdome.AgreementVersion, int, error) {
	s.limit, s.offset = limit, offset
	return make([]*thunderdome.AgreementVersion, 0), 42, s.err
}

func (s *agreementStub) AgreementSave(_ context.Context, _ string, userID string, in thunderdome.AgreementInput,
) (*thunderdome.TeamAgreement, error) {
	s.userID, s.in = userID, &in
	return &thunderdome.TeamAgreement{Version: 8}, s.err
}

func (s *agreementStub) AgreementAcknowledge(_ context.Context, _ string, userID string, version int) error {
	s.userID, s.version = userID, version
	return s.err
}

func (s *agreementStub) AgreementSetSettings(_ context.Context, _ string, settings thunderdome.AgreementSettings) error {
	s.settings = &settings
	return s.err
}

func (s *agreementStub) AgreementReview(_ context.Context, _ string, userID string) error {
	s.userID = userID
	return s.err
}

func agreementCall(stub *agreementStub, handler func(*Service) http.HandlerFunc, target string, body string,
	teamID string,
) *httptest.ResponseRecorder {
	validate = validator.New()
	s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), AgreementDataSvc: stub}
	r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	r.SetPathValue("teamId", teamID)
	w := httptest.NewRecorder()
	handler(s)(w, r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "member")))

	return w
}

func TestHandleTeamAgreementSave(t *testing.T) {
	t.Run("saves trimmed agreements for the person", func(t *testing.T) {
		stub := &agreementStub{}
		w := agreementCall(stub, (*Service).handleTeamAgreementSave, "/",
			`{"version":7,"note":" why ","items":[{"title":" Be on time ","text":" x ","category":"meetings"}]}`, agreementTeamID)

		assert.Equal(t, http.StatusOK, w.Code)
		require.NotNil(t, stub.in)
		assert.Equal(t, "member", stub.userID)
		assert.Equal(t, 7, stub.in.Version)
		assert.Equal(t, "why", stub.in.Note)
		assert.Equal(t, thunderdome.AgreementItem{Title: "Be on time", Text: "x", Category: "meetings"}, *stub.in.Items[0])
	})

	for name, body := range map[string]string{
		"not JSON":         `{`,
		"no title":         `{"items":[{"title":"  "}]}`,
		"title too long":   `{"items":[{"title":"` + strings.Repeat("a", 201) + `"}]}`,
		"unknown category": `{"items":[{"title":"a","category":"lunch"}]}`,
		"an ID that isn't": `{"items":[{"id":"1","title":"a"}]}`,
		"negative version": `{"version":-1}`,
		"too many":         `{"items":[` + strings.TrimSuffix(strings.Repeat(`{"title":"a"},`, 51), ",") + `]}`,
	} {
		t.Run("refuses "+name, func(t *testing.T) {
			stub := &agreementStub{}
			w := agreementCall(stub, (*Service).handleTeamAgreementSave, "/", body, agreementTeamID)
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Nil(t, stub.in)
		})
	}
}

func TestTeamAgreementFailures(t *testing.T) {
	for _, tt := range []struct {
		err  error
		code int
	}{
		{thunderdome.ErrAgreementInvalid, http.StatusBadRequest},
		{thunderdome.ErrAgreementConflict, http.StatusConflict},
		{thunderdome.ErrAgreementNotFound, http.StatusNotFound},
		{thunderdome.ErrAgreementNotMember, http.StatusForbidden},
		{errors.New("down"), http.StatusInternalServerError},
	} {
		t.Run(tt.err.Error(), func(t *testing.T) {
			for name, handler := range map[string]func(*Service) http.HandlerFunc{
				"save": (*Service).handleTeamAgreementSave, "acknowledge": (*Service).handleTeamAgreementAcknowledge,
				"review": (*Service).handleTeamAgreementReview, "settings": (*Service).handleTeamAgreementSettings,
			} {
				w := agreementCall(&agreementStub{err: tt.err}, handler, "/", `{"version":1}`, agreementTeamID)
				assert.Equal(t, tt.code, w.Code, name)
			}
		})
	}
}

func TestTeamAgreementHandlers(t *testing.T) {
	t.Run("a team ID that isn't is refused", func(t *testing.T) {
		for name, handler := range map[string]func(*Service) http.HandlerFunc{
			"get": (*Service).handleGetTeamAgreement, "versions": (*Service).handleGetTeamAgreementVersions,
			"save": (*Service).handleTeamAgreementSave, "acknowledge": (*Service).handleTeamAgreementAcknowledge,
			"review": (*Service).handleTeamAgreementReview, "settings": (*Service).handleTeamAgreementSettings,
		} {
			assert.Equal(t, http.StatusBadRequest, agreementCall(&agreementStub{}, handler, "/", `{}`, "team").Code, name)
		}
	})

	t.Run("acknowledges the version read, and gives the agreement", func(t *testing.T) {
		stub := &agreementStub{}
		w := agreementCall(stub, (*Service).handleTeamAgreementAcknowledge, "/", `{"version":7}`, agreementTeamID)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, 7, stub.version)
		assert.Equal(t, "member", stub.userID)
		assert.Contains(t, w.Body.String(), `"version":7`)

		w = agreementCall(&agreementStub{}, (*Service).handleTeamAgreementAcknowledge, "/", `{}`, agreementTeamID)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("settings take only the offered months", func(t *testing.T) {
		stub := &agreementStub{}
		w := agreementCall(stub, (*Service).handleTeamAgreementSettings, "/", `{"reviewMonths":3,"retroPrompt":true}`, agreementTeamID)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, &thunderdome.AgreementSettings{ReviewMonths: 3, RetroPrompt: true}, stub.settings)

		w = agreementCall(stub, (*Service).handleTeamAgreementSettings, "/", `{"reviewMonths":5}`, agreementTeamID)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("the history is paged, up to the most", func(t *testing.T) {
		stub := &agreementStub{}
		w := agreementCall(stub, (*Service).handleGetTeamAgreementVersions, "/?limit=500&offset=20", "", agreementTeamID)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, thunderdome.AgreementMaxVersionsPage, stub.limit)
		assert.Equal(t, 20, stub.offset)
		assert.Contains(t, w.Body.String(), `"count":42`)
	})
}
