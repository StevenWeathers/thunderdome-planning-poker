package http

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type avatarUserStub struct {
	UserDataSvc
	err      error
	saved    *thunderdome.UserAvatar
	savedFor string
	deleted  []string
}

func (s *avatarUserStub) SetUserAvatar(_ context.Context, userID string, avatar thunderdome.UserAvatar) (string, error) {
	s.saved, s.savedFor = &avatar, userID
	return "upload-1700000000000", s.err
}

func (s *avatarUserStub) GetUserAvatar(context.Context, string) (*thunderdome.UserAvatar, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &thunderdome.UserAvatar{ContentType: "image/png", Data: []byte("pixels")}, nil
}

func (s *avatarUserStub) DeleteUserAvatar(_ context.Context, userID string) error {
	s.deleted = append(s.deleted, userID)
	return s.err
}

type avatarAuthStub struct {
	AuthDataSvc
	user *thunderdome.User
}

func (s avatarAuthStub) GetSessionUserByID(context.Context, string) (*thunderdome.User, error) {
	return s.user, nil
}

type avatarSubscriptionStub struct {
	SubscriptionDataSvc
	subscribed bool
}

func (s avatarSubscriptionStub) CheckActiveSubscriber(context.Context, string) error {
	if s.subscribed {
		return nil
	}
	return errors.New("not subscribed")
}

func avatarRouter(user *thunderdome.User, stub *avatarUserStub, config *Config, subscribed bool) http.Handler {
	return New(Service{
		Config:              config,
		UserDataSvc:         stub,
		SubscriptionDataSvc: avatarSubscriptionStub{subscribed: subscribed},
		Logger:              otelzap.New(zap.NewNop()),
		Cookie:              routeCookieStub{},
		AuthDataSvc:         avatarAuthStub{user: user},
		AlertDataSvc:        routeAlertStub{},
		PokerDataSvc:        routePokerStub{},
		RetroDataSvc:        routeRetroStub{},
		StoryboardDataSvc:   routeStoryboardStub{},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

// avatarPicture is a PNG whose pixels are noise, so that it is larger than the limit on JSON requests
func avatarPicture(t *testing.T, size int) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, size, size))
	noise := rand.New(rand.NewSource(1))
	for i := range picture.Pix {
		picture.Pix[i] = byte(noise.Intn(256))
	}
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, picture))

	return file.Bytes()
}

func TestUserAvatarUpload(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	guest := &thunderdome.User{ID: ownerUserID, Type: thunderdome.GuestUserType}
	admin := &thunderdome.User{ID: otherUserID, Type: thunderdome.AdminUserType}
	large := avatarPicture(t, 300)
	require.Greater(t, int64(len(large)), maxJSONRequestBodyBytes)

	tests := []struct {
		name          string
		user          *thunderdome.User
		target        string
		subscriptions bool
		subscribed    bool
		contentType   string
		body          []byte
		status        int
	}{
		{"someone uploads their own", registered, ownerUserID, false, false, "image/png", large, http.StatusOK},
		{"a subscriber when subscriptions are on", registered, ownerUserID, true, true, "image/png", large, http.StatusOK},
		{"not a subscriber when subscriptions are on", registered, ownerUserID, true, false, "image/png", large, http.StatusForbidden},
		{"an admin bypasses the subscription", admin, ownerUserID, true, false, "image/png", large, http.StatusOK},
		{"another user's avatar is not theirs to change", registered, otherUserID, false, false, "image/png", large, http.StatusForbidden},
		{"a guest can't", guest, ownerUserID, false, false, "image/png", large, http.StatusForbidden},
		{"not declared as an image", registered, ownerUserID, false, false, "text/plain", large, http.StatusBadRequest},
		{"not really an image", registered, ownerUserID, false, false, "image/png", []byte("<html><script>"), http.StatusBadRequest},
		{"svg", registered, ownerUserID, false, false, "image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), http.StatusBadRequest},
		{"too large", registered, ownerUserID, false, false, "image/png", make([]byte, thunderdome.UserAvatarMaxBytes+1), http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &avatarUserStub{}
			handler := avatarRouter(tt.user, stub, &Config{
				FeatureUserAvatarUploads: true, SubscriptionsEnabled: tt.subscriptions,
			}, tt.subscribed)
			req := httptest.NewRequest(http.MethodPost, "/api/users/"+tt.target+"/avatar", bytes.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status != http.StatusOK {
				assert.Nil(t, stub.saved)
				return
			}
			assert.Contains(t, rec.Body.String(), "upload-1700000000000")
			assert.Equal(t, tt.target, stub.savedFor)
			assert.Equal(t, "image/png", stub.saved.ContentType)
			stored, err := png.Decode(bytes.NewReader(stub.saved.Data))
			require.NoError(t, err)
			assert.Equal(t, thunderdome.UserAvatarSize, stored.Bounds().Dx())
		})
	}
}

func TestGetUserAvatarImage(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	get := func(err error) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		// anyone signed in may see another person's avatar
		avatarRouter(registered, &avatarUserStub{err: err}, &Config{}, false).ServeHTTP(rec,
			httptest.NewRequest(http.MethodGet, "/api/users/"+otherUserID+"/avatar", nil))
		return rec
	}

	rec := get(nil)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "image/png", rec.Header().Get("Content-Type"))
	assert.Equal(t, "private, max-age=3600", rec.Header().Get("Cache-Control"))
	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "pixels", rec.Body.String())

	assert.Equal(t, http.StatusNotFound, get(thunderdome.ErrAvatarNotFound).Code)
}

func TestUserAvatarDelete(t *testing.T) {
	tests := []struct {
		name    string
		user    *thunderdome.User
		target  string
		status  int
		deleted []string
	}{
		{"someone removes their own", &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}, ownerUserID, http.StatusOK, []string{ownerUserID}},
		{"an admin removes anyone's", &thunderdome.User{ID: otherUserID, Type: thunderdome.AdminUserType}, ownerUserID, http.StatusOK, []string{ownerUserID}},
		{"not another user's", &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}, otherUserID, http.StatusForbidden, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &avatarUserStub{}
			rec := httptest.NewRecorder()

			// removing stays possible when uploads are turned off
			avatarRouter(tt.user, stub, &Config{}, false).ServeHTTP(rec,
				httptest.NewRequest(http.MethodDelete, "/api/users/"+tt.target+"/avatar", nil))

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.deleted, stub.deleted)
		})
	}
}

func TestUserAvatarUploadsTurnedOff(t *testing.T) {
	registered := &thunderdome.User{ID: ownerUserID, Type: thunderdome.RegisteredUserType}
	handler := avatarRouter(registered, &avatarUserStub{}, &Config{FeatureUserAvatarUploads: false}, true)
	do := func(body []byte) int {
		req := httptest.NewRequest(http.MethodPost, "/api/users/"+ownerUserID+"/avatar", bytes.NewReader(body))
		req.Header.Set("Content-Type", "image/png")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	assert.Equal(t, http.StatusNotFound, do(avatarPicture(t, 10)))
	// the path loses its exemption from the request limit too
	assert.Equal(t, http.StatusRequestEntityTooLarge, do(make([]byte, 2*maxJSONRequestBodyBytes)))
}

func TestIsUserAvatarUpload(t *testing.T) {
	tests := []struct {
		method, path string
		want         bool
	}{
		{http.MethodPost, "/p/api/users/1/avatar", true},
		{http.MethodPut, "/p/api/users/1/avatar", false},
		{http.MethodPost, "/p/api/users/1/avatars", false},
		{http.MethodPost, "/p/api/users/1/teams/2/avatar", false},
		{http.MethodPost, "/p/api/users//avatar", false},
		{http.MethodPost, "/api/users/1/avatar", false},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, "/", strings.NewReader(""))
		req.URL.Path = tt.path
		assert.Equal(t, tt.want, isUserAvatarUpload(req, "/p"), tt.method+" "+tt.path)
	}
}
