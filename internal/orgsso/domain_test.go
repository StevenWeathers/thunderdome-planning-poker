package orgsso

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type fakeResolver struct {
	records map[string][]string
	err     error
	asked   []string
}

func (r *fakeResolver) LookupTXT(_ context.Context, name string) ([]string, error) {
	r.asked = append(r.asked, name)
	if r.err != nil {
		return nil, r.err
	}
	records, ok := r.records[name]
	if !ok {
		return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
	}

	return records, nil
}

func TestDomainHasRecord(t *testing.T) {
	name := thunderdome.OrgSSODNSRecordPrefix + ".example.com"
	value := thunderdome.OrgSSODNSValuePrefix + "token-1"

	tests := []struct {
		name     string
		resolver *fakeResolver
		want     bool
		wantErr  bool
	}{
		{"has the record", &fakeResolver{records: map[string][]string{name: {"other", value}}}, true, false},
		{"another token", &fakeResolver{records: map[string][]string{name: {thunderdome.OrgSSODNSValuePrefix + "token-2"}}}, false, false},
		{"bare token", &fakeResolver{records: map[string][]string{name: {"token-1"}}}, false, false},
		{"on the domain itself", &fakeResolver{records: map[string][]string{"example.com": {value}}}, false, false},
		{"no record", &fakeResolver{}, false, false},
		{"dns unreachable", &fakeResolver{err: &net.DNSError{Err: "timeout", IsTimeout: true}}, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DomainHasRecord(context.Background(), tt.resolver, "example.com", "token-1")
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

type fakeRunnerStore struct {
	due          []thunderdome.OrgSSODomainCheck
	checked      map[string]bool
	unsubscribed []string
	released     []string
	revoked      map[string][]string
}

func (s *fakeRunnerStore) DomainsDueForCheck(context.Context, time.Time) ([]thunderdome.OrgSSODomainCheck, error) {
	return s.due, nil
}

func (s *fakeRunnerStore) RecordDomainCheck(_ context.Context, check thunderdome.OrgSSODomainCheck, ok bool) error {
	if s.checked == nil {
		s.checked = make(map[string]bool)
	}
	s.checked[check.Domain] = ok
	return nil
}

func (s *fakeRunnerStore) UnsubscribedOrganizations(context.Context) ([]string, error) {
	return s.unsubscribed, nil
}

func (s *fakeRunnerStore) ReleaseUnsubscribed(_ context.Context, orgID string) ([]string, error) {
	s.released = append(s.released, orgID)
	return s.revoked[orgID], nil
}

func TestRunnerRunOnce(t *testing.T) {
	good := thunderdome.OrgSSODNSRecordPrefix + ".good.example"
	store := &fakeRunnerStore{
		due: []thunderdome.OrgSSODomainCheck{
			{OrganizationID: "org-1", Domain: "good.example", Token: "token-1"},
			{OrganizationID: "org-1", Domain: "gone.example", Token: "token-2"},
		},
		unsubscribed: []string{"org-2"},
		revoked:      map[string][]string{"org-2": {"user-1"}},
	}
	resolver := &fakeResolver{records: map[string][]string{good: {thunderdome.OrgSSODNSValuePrefix + "token-1"}}}
	var disconnected []string
	var forgotten []string
	runner := &Runner{
		Store: store, Resolver: resolver, Logger: otelzap.New(zap.NewNop()), SubscriptionsEnabled: true,
		Disconnect: func(ids []string) { disconnected = append(disconnected, ids...) },
		Forget:     func(orgID string) { forgotten = append(forgotten, orgID) },
	}

	runner.RunOnce(context.Background())

	assert.Equal(t, map[string]bool{"good.example": true, "gone.example": false}, store.checked)
	assert.Equal(t, []string{"org-2"}, store.released)
	assert.Equal(t, []string{"user-1"}, disconnected)
	assert.Contains(t, forgotten, "org-2")
}

func TestRunnerKeepsDomainsWhenDNSIsDown(t *testing.T) {
	store := &fakeRunnerStore{due: []thunderdome.OrgSSODomainCheck{{OrganizationID: "org-1", Domain: "a.example", Token: "t"}}}
	runner := &Runner{
		Store: store, Resolver: &fakeResolver{err: errors.New("dns down")}, Logger: otelzap.New(zap.NewNop()),
		Disconnect: func([]string) {}, Forget: func(string) {},
	}

	runner.RunOnce(context.Background())

	require.NotContains(t, store.checked, "a.example", "an outage isn't recorded as a failing domain")
}

func TestRunnerSkipsSubscriptionsWhenOff(t *testing.T) {
	store := &fakeRunnerStore{unsubscribed: []string{"org-2"}}
	runner := &Runner{
		Store: store, Resolver: &fakeResolver{}, Logger: otelzap.New(zap.NewNop()),
		Disconnect: func([]string) {}, Forget: func(string) {},
	}

	runner.RunOnce(context.Background())

	assert.Empty(t, store.released, "self-hosted instances have no subscriptions to lapse")
}
