package integration

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// what a connection was last used for
const (
	UsedForTest        = "test"
	UsedForPokerImport = "poker_import"
	UsedForSearch      = "search"
	UsedForEstimate    = "estimate"
	UsedForIssue       = "create_issue"
	UsedForPage        = "publish_page"
)

// Store keeps connections and their secrets
type Store interface {
	ListConnections(ctx context.Context, userID string) ([]thunderdome.Connection, error)
	GetConnection(ctx context.Context, connectionID string) (thunderdome.Connection, error)
	// GetSecret returns thunderdome.ErrConnectionReconnectRequired when the secret can no longer be decrypted
	GetSecret(ctx context.Context, connectionID string) (thunderdome.ConnectionSecret, error)
	CreateConnection(ctx context.Context, conn thunderdome.Connection, secret thunderdome.ConnectionSecret) (thunderdome.Connection, error)
	ReplaceSecret(ctx context.Context, userID string, connectionID string, secret thunderdome.ConnectionSecret, expiresAt *time.Time) (thunderdome.Connection, error)
	DeleteConnection(ctx context.Context, userID string, connectionID string) error
	// RecordUse marks the connection as working
	RecordUse(ctx context.Context, connectionID string, usedFor string) error
	// RecordFailure notes why a call failed, and when reconnect is true that the token has to be replaced
	RecordFailure(ctx context.Context, connectionID string, code string, reconnect bool) error
	SetAccess(ctx context.Context, userID string, connectionID string, access string) (thunderdome.Connection, error)
}

// SubscriptionChecker returns an error when the user has no subscription of their own, or through a team or organization
type SubscriptionChecker interface {
	CheckActiveSubscriber(ctx context.Context, userID string) error
}

// Actor is the signed in person asking for something
type Actor struct {
	UserID string
	// IsAdmin is a global admin, who may see and remove connections but never use them
	IsAdmin bool
}

// NewConnection is what a person gives to connect to a tool
type NewConnection struct {
	// AllowWrite lets the connection change things in the tool
	AllowWrite bool
	Provider   string
	Name       string
	Address    string
	Account    string
	Token      string
	ExpiresAt  *time.Time
}

// Service holds the rules for connections. Everything that uses one goes through it, so that ownership and
// subscription are checked the same way on every path.
type Service struct {
	Registry             *Registry
	Store                Store
	Subscriptions        SubscriptionChecker
	SubscriptionsEnabled bool
	HTTPClient           *http.Client
	Logger               *otelzap.Logger
	Estimates            EstimateStore
	Links                LinkStore
	Images               ImageStore
	Imports              ImportStore
	ImportProjects       ImportProjectStore
	Writer               ImportWriter
	// AttachmentsEnabled is set where files are kept outside the database, which attachments need. AttachmentMaxBytes is
	// the largest file that may be attached.
	AttachmentsEnabled bool
	AttachmentMaxBytes int64
	// ProjectAttachmentsMaxBytes is the most a project's attachments may take up together
	ProjectAttachmentsMaxBytes int64
	// PathPrefix is where the app is served from, which addresses of its own images begin with
	PathPrefix string
	// OnStoriesChanged is told when a game's stories were changed in the background, and may be nil
	OnStoriesChanged func(pokerID string)
	notifyMu         sync.Mutex
	// Wake tells whoever calls RunDue there is new work, and may be nil
	Wake chan struct{}
}

// Providers describes the tools that can be connected to
func (s *Service) Providers() []Descriptor {
	return s.Registry.Descriptors()
}

// List returns a person's connections. It needs no subscription, so that tokens can still be removed after one ends.
func (s *Service) List(ctx context.Context, actor Actor, ownerID string) ([]thunderdome.Connection, error) {
	if actor.UserID != ownerID && !actor.IsAdmin {
		return nil, thunderdome.ErrConnectionOwnerOnly
	}

	return s.Store.ListConnections(ctx, ownerID)
}

// Delete removes a connection, which needs no subscription
func (s *Service) Delete(ctx context.Context, actor Actor, ownerID string, connectionID string) error {
	if actor.UserID != ownerID && !actor.IsAdmin {
		return thunderdome.ErrConnectionOwnerOnly
	}

	return s.Store.DeleteConnection(ctx, ownerID, connectionID)
}

// Create saves a connection after the tool has accepted it
func (s *Service) Create(ctx context.Context, actor Actor, ownerID string, input NewConnection) (thunderdome.Connection, error) {
	var conn thunderdome.Connection
	if actor.UserID != ownerID {
		return conn, thunderdome.ErrConnectionOwnerOnly
	}
	if err := s.checkSubscribed(ctx, actor); err != nil {
		return conn, err
	}

	provider, err := s.Registry.Provider(input.Provider)
	if err != nil {
		return conn, err
	}
	descriptor := provider.Descriptor()
	address, err := NormalizeAddress(input.Address, descriptor.RequiresHTTPS)
	if err != nil {
		return conn, err
	}

	if input.AllowWrite && descriptor.ReadOnly {
		return conn, thunderdome.ErrConnectionUnsupported
	}

	name, account, token := strings.TrimSpace(input.Name), strings.TrimSpace(input.Account), strings.TrimSpace(input.Token)
	if name == "" {
		parsed, _ := url.Parse(address)
		name = parsed.Host
	}
	if descriptor.AccountRequired && account == "" {
		return conn, thunderdome.ErrConnectionAccountRequired
	}
	if token == "" || len(token) > thunderdome.ConnectionTokenMaxLength ||
		len([]rune(name)) > thunderdome.ConnectionNameMaxLength || len(account) > thunderdome.ConnectionAccountMaxLength {
		return conn, thunderdome.ErrConnectionInvalid
	}

	conn = thunderdome.Connection{
		UserID: ownerID, Provider: descriptor.ID, AuthType: thunderdome.ConnectionAuthToken, Name: name,
		BaseURL: address, APIURL: address, Account: account, ExpiresAt: input.ExpiresAt,
		Access: accessFor(input.AllowWrite),
	}
	if _, err := s.verify(ctx, provider, conn, token); err != nil {
		return thunderdome.Connection{}, err
	}

	return s.Store.CreateConnection(ctx, conn, thunderdome.ConnectionSecret{Token: token})
}

// ReplaceToken swaps a connection's token once the tool has accepted the new one. The address can't be changed this
// way, so a stored token is never sent anywhere new.
func (s *Service) ReplaceToken(ctx context.Context, actor Actor, connectionID string, token string, expiresAt *time.Time,
) (thunderdome.Connection, error) {
	conn, provider, err := s.usable(ctx, actor, connectionID)
	if err != nil {
		return thunderdome.Connection{}, err
	}
	token = strings.TrimSpace(token)
	if token == "" || len(token) > thunderdome.ConnectionTokenMaxLength {
		return thunderdome.Connection{}, thunderdome.ErrConnectionInvalid
	}
	if _, err := s.verify(ctx, provider, conn, token); err != nil {
		return thunderdome.Connection{}, err
	}

	return s.Store.ReplaceSecret(ctx, actor.UserID, conn.ID, thunderdome.ConnectionSecret{Token: token}, expiresAt)
}

// SetAllowWrite changes whether the owner lets a connection change things in the tool
func (s *Service) SetAllowWrite(ctx context.Context, actor Actor, connectionID string, allow bool,
) (thunderdome.Connection, error) {
	conn, err := s.Store.GetConnection(ctx, connectionID)
	if err != nil {
		return thunderdome.Connection{}, err
	}
	if conn.UserID != actor.UserID {
		return thunderdome.Connection{}, thunderdome.ErrConnectionNotFound
	}
	// taking the permission away is always possible, giving it needs a subscription
	if allow {
		if provider, err := s.Registry.Provider(conn.Provider); err == nil && provider.Descriptor().ReadOnly {
			return thunderdome.Connection{}, thunderdome.ErrConnectionUnsupported
		}
		if err := s.checkSubscribed(ctx, actor); err != nil {
			return thunderdome.Connection{}, err
		}
	}

	return s.Store.SetAccess(ctx, actor.UserID, connectionID, accessFor(allow))
}

func accessFor(allowWrite bool) string {
	if allowWrite {
		return thunderdome.ConnectionAccessWrite
	}

	return thunderdome.ConnectionAccessRead
}

// Test checks a stored connection. It is allowed while the connection asks to be reconnected, and succeeding clears that.
func (s *Service) Test(ctx context.Context, actor Actor, connectionID string) (thunderdome.ExternalAccount, error) {
	var account thunderdome.ExternalAccount
	conn, provider, err := s.usable(ctx, actor, connectionID)
	if err != nil {
		return account, err
	}

	secret, err := s.Store.GetSecret(ctx, conn.ID)
	if errors.Is(err, thunderdome.ErrConnectionReconnectRequired) {
		s.record(ctx, conn.ID, s.Store.RecordFailure(ctx, conn.ID, err.Error(), true))
		return account, err
	} else if err != nil {
		return account, err
	}

	account, err = s.verify(ctx, provider, conn, secret.Token)
	if errors.Is(err, thunderdome.ErrConnectionUnauthorized) {
		s.Rejected(ctx, conn.ID)
		return account, err
	} else if err != nil {
		// the tool may only be unreachable, so the token is kept
		s.record(ctx, conn.ID, s.Store.RecordFailure(ctx, conn.ID, errorCode(err), false))
		return account, err
	}
	s.Used(ctx, conn.ID, UsedForTest)

	return account, nil
}

// Used records that a call with the connection worked
func (s *Service) Used(ctx context.Context, connectionID string, usedFor string) {
	s.record(ctx, connectionID, s.Store.RecordUse(ctx, connectionID, usedFor))
}

// Rejected records that the tool refused the connection's token, which then has to be replaced
func (s *Service) Rejected(ctx context.Context, connectionID string) {
	s.record(ctx, connectionID, s.Store.RecordFailure(ctx, connectionID, thunderdome.ErrConnectionUnauthorized.Error(), true))
}

// record logs a failure to keep a connection's history, which doesn't change the outcome of what was asked
func (s *Service) record(ctx context.Context, connectionID string, err error) {
	if err != nil {
		s.Logger.Ctx(ctx).Error("record connection use error", zap.Error(err), zap.String("connection_id", connectionID))
	}
}

// usable returns a connection the actor may call another tool with: their own, while subscribed
func (s *Service) usable(ctx context.Context, actor Actor, connectionID string) (thunderdome.Connection, Provider, error) {
	conn, err := s.Store.GetConnection(ctx, connectionID)
	if err != nil {
		return conn, nil, err
	}
	// not found rather than refused, so that others can't learn which connections exist
	if conn.UserID != actor.UserID {
		return thunderdome.Connection{}, nil, thunderdome.ErrConnectionNotFound
	}
	if err := s.checkSubscribed(ctx, actor); err != nil {
		return conn, nil, err
	}
	provider, err := s.Registry.Provider(conn.Provider)

	return conn, provider, err
}

func (s *Service) checkSubscribed(ctx context.Context, actor Actor) error {
	if !s.SubscriptionsEnabled || actor.IsAdmin {
		return nil
	}
	if err := s.Subscriptions.CheckActiveSubscriber(ctx, actor.UserID); err != nil {
		return thunderdome.ErrConnectionSubscriptionNeeded
	}

	return nil
}

// verify calls the tool, returning only errors that are safe to show. The address is one a person typed, so what
// answers there, or why it couldn't be reached, is only logged.
func (s *Service) verify(ctx context.Context, provider Provider, conn thunderdome.Connection, token string,
) (thunderdome.ExternalAccount, error) {
	var account thunderdome.ExternalAccount
	client, err := provider.Open(conn, StaticToken(token), s.HTTPClient)
	if err == nil {
		account, err = client.Verify(ctx)
	}

	switch {
	case err == nil:
		return account, nil
	case errors.Is(err, thunderdome.ErrConnectionUnauthorized):
		return account, thunderdome.ErrConnectionUnauthorized
	case errors.Is(err, httpx.ErrAddressNotAllowed):
		return account, thunderdome.ErrConnectionAddressNotAllowed
	default:
		s.Logger.Ctx(ctx).Warn("connection verify failed", zap.Error(err), zap.String("provider", conn.Provider))
		return account, thunderdome.ErrConnectionFailed
	}
}

func errorCode(err error) string {
	if errors.Is(err, thunderdome.ErrConnectionAddressNotAllowed) {
		return thunderdome.ErrConnectionAddressNotAllowed.Error()
	}

	return thunderdome.ErrConnectionFailed.Error()
}

// NormalizeAddress returns a tool's site address in one form, so that the same site compares equal
func NormalizeAddress(address string, requireHTTPS bool) (string, error) {
	address = strings.TrimSpace(address)
	parsed, err := url.Parse(address)
	if err != nil || len(address) > thunderdome.ConnectionAddressMaxLength || parsed.Hostname() == "" ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", thunderdome.ErrConnectionAddressInvalid
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "https" && (parsed.Scheme != "http" || requireHTTPS) {
		return "", thunderdome.ErrConnectionAddressInvalid
	}
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawPath = ""

	return parsed.String(), nil
}
