package http

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/go-playground/validator/v10"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gorilla/securecookie"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	passkeyTestUserID = "9f5a1c3e-6f0a-4d4e-8a55-3b1c2d7e8f90"
	passkeyTestRPID   = "example.com"
	passkeyTestOrigin = "https://example.com"
)

// passkeyAuthStub keeps what the passkey endpoints store in memory
type passkeyAuthStub struct {
	AuthDataSvc
	challenges     map[string]passkeyStubChallenge
	usedChallenges map[string]bool
	passkeys       []*thunderdome.Passkey
	nextID         int
	noAccount      bool
	endedSessions  []string
	reauthErr      error
	mfa            bool
	recovered      []string
	// loginErr is what AuthUserPasskey fails with, once the passkey itself checks out
	loginErr error
}

type passkeyStubChallenge struct {
	userID string
	data   []byte
}

func (s *passkeyAuthStub) CreatePasskeyChallenge(_ context.Context, userID string, data []byte) (string, error) {
	token := "challenge-" + string(rune('a'+len(s.challenges)))
	s.challenges[token] = passkeyStubChallenge{userID: userID, data: data}
	return token, nil
}

func (s *passkeyAuthStub) ConsumePasskeyChallenge(_ context.Context, token string, userID string) ([]byte, error) {
	c, ok := s.challenges[token]
	if !ok || c.userID != userID {
		return nil, thunderdome.ErrPasskeyInvalid
	}
	delete(s.challenges, token)
	return c.data, nil
}

func (s *passkeyAuthStub) UsePasskeyLoginChallenge(_ context.Context, challenge string) error {
	if s.usedChallenges[challenge] {
		return thunderdome.ErrPasskeyInvalid
	}
	s.usedChallenges[challenge] = true
	return nil
}

func (s *passkeyAuthStub) UserRecoverPassword(_ context.Context, userID string, _ string) (string, string, error) {
	s.recovered = append(s.recovered, userID)
	return "Thor", "thor@example.com", nil
}

func (s *passkeyAuthStub) DeleteUserSessionsExcept(_ context.Context, userID string, keep string) error {
	s.endedSessions = append(s.endedSessions, userID+" except "+keep)
	return nil
}

func (s *passkeyAuthStub) ReauthUser(_ context.Context, _ string, password string, passcode string) error {
	if s.reauthErr != nil {
		return s.reauthErr
	}
	if password != "hunter2" || (s.mfa && passcode != "123456") {
		return thunderdome.ErrReauthFailed
	}
	return nil
}

func (s *passkeyAuthStub) HasPasskeyAccount(context.Context, string) (bool, error) {
	return !s.noAccount, nil
}

func (s *passkeyAuthStub) GetUserPasskeys(_ context.Context, userID string) ([]*thunderdome.Passkey, error) {
	list := make([]*thunderdome.Passkey, 0)
	for _, p := range s.passkeys {
		if userID == passkeyTestUserID {
			list = append(list, p)
		}
	}
	return list, nil
}

func (s *passkeyAuthStub) AddUserPasskey(_ context.Context, _ string, name string, credentialID []byte, credential []byte) (*thunderdome.Passkey, error) {
	s.nextID++
	p := &thunderdome.Passkey{ID: string(rune('0' + s.nextID)), Name: name, CredentialID: credentialID, Credential: credential}
	s.passkeys = append(s.passkeys, p)
	return p, nil
}

func (s *passkeyAuthStub) DeleteUserPasskey(_ context.Context, _ string, passkeyID string) error {
	for i, p := range s.passkeys {
		if p.ID == passkeyID {
			s.passkeys = append(s.passkeys[:i], s.passkeys[i+1:]...)
			return nil
		}
	}
	return thunderdome.ErrPasskeyNotFound
}

func (s *passkeyAuthStub) AuthUserPasskey(_ context.Context, userID string, credentialID []byte, credential []byte) (*thunderdome.User, *thunderdome.Credential, string, error) {
	if s.loginErr != nil {
		return nil, nil, "", s.loginErr
	}
	for _, p := range s.passkeys {
		if bytes.Equal(p.CredentialID, credentialID) {
			p.Credential = credential
			return &thunderdome.User{ID: userID}, &thunderdome.Credential{MFAEnabled: true}, "session-id", nil
		}
	}
	return nil, nil, "", thunderdome.ErrPasskeyInvalid
}

type passkeyEmailStub struct {
	EmailService
	sent []string
}

func (s *passkeyEmailStub) SendPasskeyCloneWarning(_ string, email string, name string) error {
	s.sent = append(s.sent, "clone "+email+" "+name)
	return nil
}

func (s *passkeyEmailStub) SendPasskeyAdded(_ string, email string, name string, _ time.Time) error {
	s.sent = append(s.sent, email+" "+name)
	return nil
}

func (s *passkeyEmailStub) SendPasswordUpdate(_ string, email string) error {
	s.sent = append(s.sent, "password "+email)
	return nil
}

// socketStub records whose websockets were closed
type socketStub struct{ disconnected []string }

func (s *socketStub) DisconnectUser(userID string) { s.disconnected = append(s.disconnected, userID) }

type passkeyUserStub struct {
	UserDataSvc
}

func (passkeyUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: passkeyTestUserID, Email: "thor@example.com", Name: "Thor"}, nil
}

// softAuthenticator is a minimal authenticator, enough to complete both ceremonies
type softAuthenticator struct {
	key       *ecdsa.PrivateKey
	credID    []byte
	signCount uint32
}

func newSoftAuthenticator(t *testing.T) *softAuthenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	id := make([]byte, 32)
	_, err = rand.Read(id)
	require.NoError(t, err)

	return &softAuthenticator{key: key, credID: id}
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// challengeOf reads the challenge out of the options sent to the browser
func challengeOf(t *testing.T, options json.RawMessage) string {
	t.Helper()
	var o struct {
		PublicKey struct {
			Challenge string `json:"challenge"`
		} `json:"publicKey"`
	}
	require.NoError(t, json.Unmarshal(options, &o))
	require.NotEmpty(t, o.PublicKey.Challenge)
	return o.PublicKey.Challenge
}

func clientData(t *testing.T, kind string, challenge string) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{"type": kind, "challenge": challenge, "origin": passkeyTestOrigin})
	require.NoError(t, err)
	return data
}

func (a *softAuthenticator) create(t *testing.T, options json.RawMessage) json.RawMessage {
	t.Helper()

	rpHash := sha256.Sum256([]byte(passkeyTestRPID))
	// an uncompressed point is 0x04, then X and Y
	point, err := a.key.PublicKey.Bytes()
	require.NoError(t, err)
	coseKey, err := cbor.Marshal(map[int]any{
		1: 2, 3: -7, -1: 1,
		-2: point[1:33],
		-3: point[33:65],
	})
	require.NoError(t, err)

	var authData bytes.Buffer
	authData.Write(rpHash[:])
	authData.WriteByte(0x01 | 0x04 | 0x40) // user present, user verified, attested credential data
	_ = binary.Write(&authData, binary.BigEndian, a.signCount)
	authData.Write(make([]byte, 16)) // AAGUID
	_ = binary.Write(&authData, binary.BigEndian, uint16(len(a.credID)))
	authData.Write(a.credID)
	authData.Write(coseKey)

	attestation, err := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": authData.Bytes()})
	require.NoError(t, err)

	res, err := json.Marshal(map[string]any{
		"id": b64(a.credID), "rawId": b64(a.credID), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    b64(clientData(t, "webauthn.create", challengeOf(t, options))),
			"attestationObject": b64(attestation),
		},
	})
	require.NoError(t, err)

	return res
}

func (a *softAuthenticator) assert(t *testing.T, options json.RawMessage, userHandle []byte) json.RawMessage {
	t.Helper()
	a.signCount++

	rpHash := sha256.Sum256([]byte(passkeyTestRPID))
	var authData bytes.Buffer
	authData.Write(rpHash[:])
	authData.WriteByte(0x01 | 0x04)
	_ = binary.Write(&authData, binary.BigEndian, a.signCount)

	cd := clientData(t, "webauthn.get", challengeOf(t, options))
	cdHash := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte{}, authData.Bytes()...), cdHash[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	require.NoError(t, err)

	res, err := json.Marshal(map[string]any{
		"id": b64(a.credID), "rawId": b64(a.credID), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON": b64(cd), "authenticatorData": b64(authData.Bytes()),
			"signature": b64(sig), "userHandle": b64(userHandle),
		},
	})
	require.NoError(t, err)

	return res
}

type passkeyHarness struct {
	t       *testing.T
	s       *Service
	store   *passkeyAuthStub
	cookie  *magicLinkCookieStub
	email   *passkeyEmailStub
	sockets *socketStub
}

// newPasskeyLoginSealer signs logins as serve does, with a key of the test's own
func newPasskeyLoginSealer(key string) PasskeyLoginSealer {
	return securecookie.New([]byte(key), nil).MaxAge(int(thunderdome.PasskeyChallengeTTL.Seconds()))
}

func newPasskeyHarness(t *testing.T) *passkeyHarness {
	t.Helper()
	validate = validator.New()

	wa, err := webauthn.New(&webauthn.Config{RPID: passkeyTestRPID, RPDisplayName: "Thunderdome", RPOrigins: []string{passkeyTestOrigin}})
	require.NoError(t, err)

	store := &passkeyAuthStub{challenges: map[string]passkeyStubChallenge{}, usedChallenges: map[string]bool{}}
	cookie := &magicLinkCookieStub{}
	email := &passkeyEmailStub{}
	sockets := &socketStub{}

	return &passkeyHarness{t: t, store: store, cookie: cookie, email: email, sockets: sockets, s: &Service{
		Config:              &Config{},
		userSockets:         []socketRevoker{sockets},
		WebAuthn:            wa,
		PasskeyLoginSealer:  newPasskeyLoginSealer("passkey-test-key"),
		AuthDataSvc:         store,
		UserDataSvc:         passkeyUserStub{},
		Cookie:              cookie,
		Email:               email,
		SubscriptionDataSvc: &magicLinkSubscriptionStub{},
		Logger:              otelzap.New(zap.NewNop()),
	}}
}

// call runs a handler as the test user and decodes the data of the response
func (h *passkeyHarness) call(handler http.HandlerFunc, method string, path string, body any) (int, json.RawMessage) {
	h.t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		require.NoError(h.t, err)
		reader = bytes.NewReader(raw)
	}
	r := httptest.NewRequest(method, path, reader)
	r = r.WithContext(context.WithValue(r.Context(), contextKeyUserID, passkeyTestUserID))
	r.SetPathValue("passkeyId", strings.TrimPrefix(path, "/passkeys/"))
	w := httptest.NewRecorder()

	handler(w, r)

	var res struct {
		Data json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &res)

	return w.Code, res.Data
}

func (h *passkeyHarness) begin(handler http.HandlerFunc) passkeyBeginResponse {
	h.t.Helper()
	code, data := h.call(handler, http.MethodPost, "/begin", map[string]any{"password": "hunter2"})
	require.Equal(h.t, http.StatusOK, code)
	var res passkeyBeginResponse
	require.NoError(h.t, json.Unmarshal(data, &res))
	return res
}

func (h *passkeyHarness) register(auth *softAuthenticator, name string) int {
	h.t.Helper()
	begun := h.begin(h.s.handlePasskeyRegisterBegin())
	code, _ := h.call(h.s.handlePasskeyRegisterFinish(), http.MethodPost, "/finish", map[string]any{
		"challengeId": begun.ChallengeID, "name": name, "credential": auth.create(h.t, begun.Options),
	})
	return code
}

func (h *passkeyHarness) login(auth *softAuthenticator) int {
	h.t.Helper()
	userHandle := uuidBytes(h.t, passkeyTestUserID)
	begun := h.begin(h.s.handlePasskeyLoginBegin())
	code, _ := h.call(h.s.handlePasskeyLoginFinish(), http.MethodPost, "/finish", map[string]any{
		"challengeId": begun.ChallengeID, "credential": auth.assert(h.t, begun.Options, userHandle),
	})
	return code
}

func uuidBytes(t *testing.T, id string) []byte {
	t.Helper()
	parsed, err := newPasskeyUser(id, "", nil)
	require.NoError(t, err)
	return parsed.WebAuthnID()
}

func TestPasskeyCeremonies(t *testing.T) {
	t.Run("registers a passkey that then logs the user in", func(t *testing.T) {
		h := newPasskeyHarness(t)
		auth := newSoftAuthenticator(t)

		assert.Equal(t, http.StatusCreated, h.register(auth, "Laptop"))
		assert.Equal(t, []string{"thor@example.com Laptop"}, h.email.sent, "the owner is told")

		code, data := h.call(h.s.handlePasskeyList(), http.MethodGet, "/", nil)
		require.Equal(t, http.StatusOK, code)
		var list []map[string]any
		require.NoError(t, json.Unmarshal(data, &list))
		require.Len(t, list, 1)
		assert.Equal(t, "Laptop", list[0]["name"])
		assert.NotContains(t, list[0], "credential", "the public key and counter stay on the server")

		assert.Equal(t, http.StatusOK, h.login(auth))
		assert.Equal(t, "session-id", h.cookie.sessionID, "no second factor is asked for, even with MFA on")

		// the counter moved on, so the next login still passes
		h.cookie.sessionID = ""
		assert.Equal(t, http.StatusOK, h.login(auth))
		assert.Equal(t, "session-id", h.cookie.sessionID)
	})

	t.Run("login refuses a counter that went backwards", func(t *testing.T) {
		h := newPasskeyHarness(t)
		auth := newSoftAuthenticator(t)
		require.Equal(t, http.StatusCreated, h.register(auth, "Laptop"))
		require.Equal(t, http.StatusOK, h.login(auth))
		require.Equal(t, http.StatusOK, h.login(auth))

		auth.signCount = 0 // a copy of the passkey that hasn't seen the latest logins
		assert.Equal(t, http.StatusUnauthorized, h.login(auth))
	})

	t.Run("login refuses a signature from another key", func(t *testing.T) {
		h := newPasskeyHarness(t)
		auth := newSoftAuthenticator(t)
		require.Equal(t, http.StatusCreated, h.register(auth, "Laptop"))

		impostor := newSoftAuthenticator(t)
		impostor.credID = auth.credID
		h.cookie.sessionID = ""
		assert.Equal(t, http.StatusUnauthorized, h.login(impostor))
		assert.Empty(t, h.cookie.sessionID)
	})

	t.Run("login refuses an unknown passkey", func(t *testing.T) {
		h := newPasskeyHarness(t)
		assert.Equal(t, http.StatusUnauthorized, h.login(newSoftAuthenticator(t)))
	})

	t.Run("a challenge only works once", func(t *testing.T) {
		h := newPasskeyHarness(t)
		auth := newSoftAuthenticator(t)
		require.Equal(t, http.StatusCreated, h.register(auth, "Laptop"))

		userHandle := uuidBytes(t, passkeyTestUserID)
		begun := h.begin(h.s.handlePasskeyLoginBegin())
		body := map[string]any{"challengeId": begun.ChallengeID, "credential": auth.assert(t, begun.Options, userHandle)}
		code, _ := h.call(h.s.handlePasskeyLoginFinish(), http.MethodPost, "/finish", body)
		require.Equal(t, http.StatusOK, code)

		code, _ = h.call(h.s.handlePasskeyLoginFinish(), http.MethodPost, "/finish", body)
		assert.Equal(t, http.StatusUnauthorized, code)
	})

	t.Run("a registration challenge can't be used to log in", func(t *testing.T) {
		h := newPasskeyHarness(t)
		auth := newSoftAuthenticator(t)
		begun := h.begin(h.s.handlePasskeyRegisterBegin())

		code, _ := h.call(h.s.handlePasskeyLoginFinish(), http.MethodPost, "/finish", map[string]any{
			"challengeId": begun.ChallengeID, "credential": auth.assert(t, begun.Options, uuidBytes(t, passkeyTestUserID)),
		})
		assert.Equal(t, http.StatusUnauthorized, code)
	})

	t.Run("registration needs a name and a known challenge", func(t *testing.T) {
		h := newPasskeyHarness(t)
		auth := newSoftAuthenticator(t)
		begun := h.begin(h.s.handlePasskeyRegisterBegin())
		credential := auth.create(t, begun.Options)

		code, _ := h.call(h.s.handlePasskeyRegisterFinish(), http.MethodPost, "/finish", map[string]any{
			"challengeId": begun.ChallengeID, "name": "  ", "credential": credential,
		})
		assert.Equal(t, http.StatusBadRequest, code, "blank name")
		code, _ = h.call(h.s.handlePasskeyRegisterFinish(), http.MethodPost, "/finish", map[string]any{
			"challengeId": "unknown", "name": "Laptop", "credential": credential,
		})
		assert.Equal(t, http.StatusBadRequest, code, "unknown challenge")
		assert.Empty(t, h.store.passkeys)
	})

	t.Run("registration excludes the passkeys the user has", func(t *testing.T) {
		h := newPasskeyHarness(t)
		auth := newSoftAuthenticator(t)
		require.Equal(t, http.StatusCreated, h.register(auth, "Laptop"))

		begun := h.begin(h.s.handlePasskeyRegisterBegin())
		var o struct {
			PublicKey struct {
				ExcludeCredentials []struct {
					ID string `json:"id"`
				} `json:"excludeCredentials"`
				AuthenticatorSelection struct {
					ResidentKey      string `json:"residentKey"`
					UserVerification string `json:"userVerification"`
				} `json:"authenticatorSelection"`
			} `json:"publicKey"`
		}
		require.NoError(t, json.Unmarshal(begun.Options, &o))
		require.Len(t, o.PublicKey.ExcludeCredentials, 1)
		assert.Equal(t, b64(auth.credID), o.PublicKey.ExcludeCredentials[0].ID)
		assert.Equal(t, "required", o.PublicKey.AuthenticatorSelection.ResidentKey)
		assert.Equal(t, "required", o.PublicKey.AuthenticatorSelection.UserVerification)
	})

	t.Run("users without an email account can't register one", func(t *testing.T) {
		h := newPasskeyHarness(t)
		h.store.noAccount = true

		code, _ := h.call(h.s.handlePasskeyRegisterBegin(), http.MethodPost, "/begin", map[string]any{"password": "hunter2"})
		assert.Equal(t, http.StatusForbidden, code)
		assert.Empty(t, h.store.challenges)
	})

	t.Run("registration stops at the limit", func(t *testing.T) {
		h := newPasskeyHarness(t)
		for range thunderdome.MaxUserPasskeys {
			h.store.passkeys = append(h.store.passkeys, &thunderdome.Passkey{Credential: []byte(`{}`)})
		}

		code, _ := h.call(h.s.handlePasskeyRegisterBegin(), http.MethodPost, "/begin", map[string]any{"password": "hunter2"})
		assert.Equal(t, http.StatusBadRequest, code)
	})

	t.Run("a passkey can be deleted", func(t *testing.T) {
		h := newPasskeyHarness(t)
		require.Equal(t, http.StatusCreated, h.register(newSoftAuthenticator(t), "Laptop"))

		code, _ := h.call(h.s.handlePasskeyDelete(), http.MethodDelete, "/passkeys/not-a-uuid", nil)
		assert.Equal(t, http.StatusBadRequest, code)
		id := "3b8e2a52-3a53-4d7e-bf5c-0f6c5f0e9a11"
		h.store.passkeys[0].ID = id
		code, _ = h.call(h.s.handlePasskeyDelete(), http.MethodDelete, "/passkeys/"+id, nil)
		assert.Equal(t, http.StatusOK, code)
		code, _ = h.call(h.s.handlePasskeyDelete(), http.MethodDelete, "/passkeys/"+id, nil)
		assert.Equal(t, http.StatusNotFound, code)
	})

	t.Run("data errors are server errors", func(t *testing.T) {
		h := newPasskeyHarness(t)
		h.s.AuthDataSvc = &failingPasskeyAuthStub{passkeyAuthStub: h.store}

		code, _ := h.call(h.s.handlePasskeyRegisterBegin(), http.MethodPost, "/begin", map[string]any{"password": "hunter2"})
		assert.Equal(t, http.StatusInternalServerError, code)
	})
}

type failingPasskeyAuthStub struct{ *passkeyAuthStub }

func (*failingPasskeyAuthStub) CreatePasskeyChallenge(context.Context, string, []byte) (string, error) {
	return "", errors.New("db down")
}

func TestPasskeyLoginChallengeIsNotStored(t *testing.T) {
	t.Run("starting a login writes nothing", func(t *testing.T) {
		h := newPasskeyHarness(t)
		// starting a login never reaches the data service, which fails if it does
		h.s.AuthDataSvc = &failingPasskeyAuthStub{passkeyAuthStub: h.store}

		for range 3 {
			begun := h.begin(h.s.handlePasskeyLoginBegin())
			assert.NotEmpty(t, begun.ChallengeID)
		}
		assert.Empty(t, h.store.challenges)
		assert.Empty(t, h.store.usedChallenges)
	})

	t.Run("a token that was altered or signed with another key is refused", func(t *testing.T) {
		h := newPasskeyHarness(t)
		auth := newSoftAuthenticator(t)
		require.Equal(t, http.StatusCreated, h.register(auth, "Laptop"))
		userHandle := uuidBytes(t, passkeyTestUserID)

		begun := h.begin(h.s.handlePasskeyLoginBegin())
		credential := auth.assert(t, begun.Options, userHandle)
		forged, err := newPasskeyLoginSealer("another-key").Encode(passkeyLoginSealName, map[string]any{
			"challenge": challengeOf(t, begun.Options),
		})
		require.NoError(t, err)

		for name, token := range map[string]string{"altered": begun.ChallengeID + "x", "another key": forged} {
			code, _ := h.call(h.s.handlePasskeyLoginFinish(), http.MethodPost, "/finish", map[string]any{
				"challengeId": token, "credential": credential,
			})
			assert.Equal(t, http.StatusUnauthorized, code, name)
		}
		assert.Empty(t, h.store.usedChallenges, "nothing is recorded without a valid token")
	})

	t.Run("a login no passkey signed records nothing", func(t *testing.T) {
		h := newPasskeyHarness(t)
		assert.Equal(t, http.StatusUnauthorized, h.login(newSoftAuthenticator(t)))
		assert.Empty(t, h.store.usedChallenges)
	})
}

func (s *magicLinkCookieStub) ValidateSessionCookie(http.ResponseWriter, *http.Request) (string, error) {
	return "current-session", nil
}

func TestPasskeyRemovalEndsOtherSessions(t *testing.T) {
	h := newPasskeyHarness(t)
	require.Equal(t, http.StatusCreated, h.register(newSoftAuthenticator(t), "Laptop"))
	h.store.passkeys[0].ID = "3b8e2a52-3a53-4d7e-bf5c-0f6c5f0e9a11"

	code, _ := h.call(h.s.handlePasskeyDelete(), http.MethodDelete, "/passkeys/3b8e2a52-3a53-4d7e-bf5c-0f6c5f0e9a11", nil)

	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, []string{passkeyTestUserID + " except current-session"}, h.store.endedSessions)
	assert.Equal(t, []string{passkeyTestUserID}, h.sockets.disconnected, "the ended sessions' sockets close")
}

func TestAdminPasswordUpdateRecoversTheAccount(t *testing.T) {
	h := newPasskeyHarness(t)
	update := func(body any) int {
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		r := httptest.NewRequest(http.MethodPatch, "/", bytes.NewReader(raw))
		r = r.WithContext(context.WithValue(r.Context(), contextKeyUserID, "admin-id"))
		r.SetPathValue("userId", passkeyTestUserID)
		w := httptest.NewRecorder()
		h.s.handleAdminUpdateUserPassword()(w, r)
		return w.Code
	}

	assert.Equal(t, http.StatusBadRequest, update(map[string]string{"password1": "new-password", "password2": "other"}))
	assert.Empty(t, h.store.recovered)

	assert.Equal(t, http.StatusOK, update(map[string]string{"password1": "new-password", "password2": "new-password"}))
	assert.Equal(t, []string{passkeyTestUserID}, h.store.recovered, "sessions, passkeys and login links go")
	assert.Equal(t, []string{passkeyTestUserID}, h.sockets.disconnected)
	assert.Equal(t, []string{"password thor@example.com"}, h.email.sent)
}

func TestPasskeyCloneWarningEmailsTheOwner(t *testing.T) {
	h := newPasskeyHarness(t)
	auth := newSoftAuthenticator(t)
	require.Equal(t, http.StatusCreated, h.register(auth, "Laptop"))
	require.Equal(t, http.StatusOK, h.login(auth))
	require.Equal(t, http.StatusOK, h.login(auth))

	auth.signCount = 0
	assert.Equal(t, http.StatusUnauthorized, h.login(auth))
	assert.Contains(t, h.email.sent, "clone thor@example.com Laptop")
}

func TestAdminPasskeys(t *testing.T) {
	h := newPasskeyHarness(t)
	require.Equal(t, http.StatusCreated, h.register(newSoftAuthenticator(t), "Laptop"))
	id := "3b8e2a52-3a53-4d7e-bf5c-0f6c5f0e9a11"
	h.store.passkeys[0].ID = id

	admin := func(handler http.HandlerFunc, method string, userID string, passkeyID string) int {
		r := httptest.NewRequest(method, "/", nil)
		r = r.WithContext(context.WithValue(r.Context(), contextKeyUserID, "admin-id"))
		r.SetPathValue("userId", userID)
		r.SetPathValue("passkeyId", passkeyID)
		w := httptest.NewRecorder()
		handler(w, r)
		return w.Code
	}

	assert.Equal(t, http.StatusOK, admin(h.s.handleAdminPasskeyList(), http.MethodGet, passkeyTestUserID, ""))
	assert.Equal(t, http.StatusBadRequest, admin(h.s.handleAdminPasskeyList(), http.MethodGet, "nope", ""))
	assert.Equal(t, http.StatusBadRequest, admin(h.s.handleAdminPasskeyDelete(), http.MethodDelete, passkeyTestUserID, "nope"))

	assert.Equal(t, http.StatusOK, admin(h.s.handleAdminPasskeyDelete(), http.MethodDelete, passkeyTestUserID, id))
	assert.Equal(t, []string{passkeyTestUserID + " except "}, h.store.endedSessions, "every session ends")
	assert.Equal(t, []string{passkeyTestUserID}, h.sockets.disconnected)
	assert.Equal(t, http.StatusNotFound, admin(h.s.handleAdminPasskeyDelete(), http.MethodDelete, passkeyTestUserID, id))
}

func TestIPLimiter(t *testing.T) {
	l := newIPLimiter(2, time.Minute)
	now := time.Now()

	assert.True(t, l.allow("1.1.1.1", now))
	assert.True(t, l.allow("1.1.1.1", now))
	assert.False(t, l.allow("1.1.1.1", now), "over the limit")
	assert.True(t, l.allow("2.2.2.2", now), "another address")
	assert.True(t, l.allow("1.1.1.1", now.Add(2*time.Minute)), "a new window")
}

func TestClientAddr(t *testing.T) {
	private := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("fc00::/7"),
	}
	cdn := append([]netip.Prefix{netip.MustParsePrefix("198.51.100.0/24")}, private...)

	tests := []struct {
		name    string
		remote  string
		xff     []string
		trusted []netip.Prefix
		want    string
	}{
		{name: "no proxy", remote: "203.0.113.9:5555", trusted: private, want: "203.0.113.9"},
		{name: "a client can't name itself without a proxy", remote: "203.0.113.9:5555", xff: []string{"6.6.6.6"},
			trusted: private, want: "203.0.113.9"},
		{name: "nothing trusted", remote: "10.0.0.1:5555", xff: []string{"203.0.113.9"}, want: "10.0.0.1"},
		{name: "one trusted proxy", remote: "10.0.0.1:5555", xff: []string{"203.0.113.9"}, trusted: private,
			want: "203.0.113.9"},
		{name: "entries the client wrote are ignored", remote: "10.0.0.1:5555", xff: []string{"6.6.6.6, 203.0.113.9"},
			trusted: private, want: "203.0.113.9"},
		{name: "an untrusted CDN is the client", remote: "10.0.0.1:5555", xff: []string{"203.0.113.9, 198.51.100.7"},
			trusted: private, want: "198.51.100.7"},
		{name: "a trusted CDN names the client", remote: "10.0.0.1:5555",
			xff: []string{"6.6.6.6, 203.0.113.9", "198.51.100.7"}, trusted: cdn, want: "203.0.113.9"},
		{name: "a client on the private network", remote: "10.0.0.1:5555", xff: []string{"10.0.0.8"}, trusted: private,
			want: "10.0.0.8"},
		{name: "a malformed entry stops at the last trusted hop", remote: "10.0.0.1:5555",
			xff: []string{"203.0.113.9, nonsense"}, trusted: private, want: "10.0.0.1"},
		{name: "IPv6 is counted by its /64", remote: "[2001:db8:1:2:aaaa::1]:5555", trusted: private,
			want: "2001:db8:1:2::/64"},
		{name: "IPv6 behind a proxy", remote: "[fd00::1]:5555", xff: []string{"2001:db8:1:2:bbbb::9"}, trusted: private,
			want: "2001:db8:1:2::/64"},
		{name: "IPv4 mapped into IPv6", remote: "[::ffff:203.0.113.9]:5555", want: "203.0.113.9"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tt.remote
			for _, value := range tt.xff {
				r.Header.Add("X-Forwarded-For", value)
			}

			assert.Equal(t, tt.want, clientAddr(r, tt.trusted))
		})
	}
}

func TestPasskeyLoginBeginIsRateLimited(t *testing.T) {
	h := newPasskeyHarness(t)
	h.s.passkeyLoginLimiter = newIPLimiter(1, time.Minute)

	code, _ := h.call(h.s.handlePasskeyLoginBegin(), http.MethodPost, "/begin", nil)
	assert.Equal(t, http.StatusOK, code)
	code, _ = h.call(h.s.handlePasskeyLoginBegin(), http.MethodPost, "/begin", nil)
	assert.Equal(t, http.StatusTooManyRequests, code)
}

func TestPasskeyRegistrationNeedsReauth(t *testing.T) {
	begin := func(h *passkeyHarness, body any) (int, string) {
		code, _ := h.call(h.s.handlePasskeyRegisterBegin(), http.MethodPost, "/begin", body)
		return code, ""
	}

	t.Run("a wrong or missing password is refused and starts nothing", func(t *testing.T) {
		h := newPasskeyHarness(t)

		code, _ := begin(h, map[string]any{"password": "wrong"})
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = begin(h, map[string]any{})
		assert.Equal(t, http.StatusForbidden, code)
		assert.Empty(t, h.store.challenges)
	})

	t.Run("2FA users also need their passcode", func(t *testing.T) {
		h := newPasskeyHarness(t)
		h.store.mfa = true

		code, _ := begin(h, map[string]any{"password": "hunter2"})
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = begin(h, map[string]any{"password": "hunter2", "passcode": "123456"})
		assert.Equal(t, http.StatusOK, code)
	})

	t.Run("accounts without a password are told to set one", func(t *testing.T) {
		h := newPasskeyHarness(t)
		h.store.reauthErr = thunderdome.ErrReauthNeedsPassword

		code, _ := begin(h, map[string]any{"password": ""})
		assert.Equal(t, http.StatusForbidden, code)
	})

	t.Run("a lockout is a 429 and emails the user", func(t *testing.T) {
		h := newPasskeyHarness(t)
		h.store.reauthErr = &thunderdome.MFALockoutError{UserName: "Thor", Email: "thor@example.com", Minutes: 15}
		h.s.Email = &passkeyLockoutEmailStub{passkeyEmailStub: h.email}

		code, _ := begin(h, map[string]any{"password": "hunter2", "passcode": "000000"})
		assert.Equal(t, http.StatusTooManyRequests, code)
		assert.Equal(t, []string{"lockout thor@example.com"}, h.email.sent)
	})

	t.Run("guesses are limited", func(t *testing.T) {
		h := newPasskeyHarness(t)
		h.s.reauthLimiter = newIPLimiter(2, time.Minute)

		for range 2 {
			code, _ := begin(h, map[string]any{"password": "wrong"})
			assert.Equal(t, http.StatusForbidden, code)
		}
		code, _ := begin(h, map[string]any{"password": "hunter2"})
		assert.Equal(t, http.StatusTooManyRequests, code, "even the right one waits")
	})
}

type passkeyLockoutEmailStub struct{ *passkeyEmailStub }

func (s *passkeyLockoutEmailStub) SendMFALockout(_ string, email string, _ int, _ bool, _ bool) error {
	s.sent = append(s.sent, "lockout "+email)
	return nil
}

func TestIPLimiterSweepAndCap(t *testing.T) {
	now := time.Now()

	t.Run("stale clients are dropped, not on every request", func(t *testing.T) {
		l := newIPLimiter(1, time.Minute)
		l.allow("old", now)
		l.allow("trigger", now)
		assert.Len(t, l.hits, 2)

		// within the window of the last sweep nothing is scanned, even if an entry is stale by then
		l.nextSweep = now.Add(10 * time.Minute)
		l.allow("later", now.Add(2*time.Minute))
		assert.Contains(t, l.hits, "old")

		l.nextSweep = now
		l.allow("later", now.Add(2*time.Minute))
		assert.NotContains(t, l.hits, "old")
		assert.NotContains(t, l.hits, "trigger")
	})

	t.Run("memory is bounded, so a flood of new addresses is let through untracked", func(t *testing.T) {
		l := newIPLimiter(1, time.Hour)
		for i := range maxTrackedClients {
			l.hits[fmt.Sprint(i)] = &ipWindow{start: now, count: 1}
		}
		l.nextSweep = now.Add(time.Hour)

		assert.True(t, l.allow("new-1", now))
		assert.True(t, l.allow("new-1", now))
		assert.Len(t, l.hits, maxTrackedClients)
		assert.False(t, l.allow("5", now), "tracked clients are still limited")
	})

	t.Run("reset forgets a client", func(t *testing.T) {
		l := newIPLimiter(1, time.Hour)
		l.allow("a", now)
		assert.False(t, l.allow("a", now))

		l.reset("a")
		assert.True(t, l.allow("a", now))
	})
}

func TestRightPasswordDoesNotCountAgainstTheLimit(t *testing.T) {
	h := newPasskeyHarness(t)
	h.s.reauthLimiter = newIPLimiter(2, time.Minute)

	for range 5 {
		code, _ := h.call(h.s.handlePasskeyRegisterBegin(), http.MethodPost, "/begin", map[string]any{"password": "hunter2"})
		assert.Equal(t, http.StatusOK, code)
	}
}
