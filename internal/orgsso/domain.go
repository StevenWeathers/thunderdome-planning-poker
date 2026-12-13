package orgsso

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// dnsTimeout bounds a domain's TXT lookup
const dnsTimeout = 5 * time.Second

// TXTResolver looks up DNS TXT records, net.Resolver is one
type TXTResolver interface {
	LookupTXT(ctx context.Context, name string) ([]string, error)
}

// DomainHasRecord reports whether the domain's verification record holds the token. A lookup that finds no record
// is a failed check, not an error. Only an error reaching DNS is returned, so an outage isn't taken for a failure.
func DomainHasRecord(ctx context.Context, resolver TXTResolver, domain string, token string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, dnsTimeout)
	defer cancel()

	records, err := resolver.LookupTXT(ctx, thunderdome.OrgSSODNSRecordPrefix+"."+domain)
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
		return false, nil
	} else if err != nil {
		return false, err
	}

	want := []byte(thunderdome.OrgSSODNSValuePrefix + token)
	for _, record := range records {
		if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(record)), want) == 1 {
			return true, nil
		}
	}

	return false, nil
}

// RunnerStore is where the runner finds what to check and records what it found
type RunnerStore interface {
	DomainsDueForCheck(ctx context.Context, checkedBefore time.Time) ([]thunderdome.OrgSSODomainCheck, error)
	RecordDomainCheck(ctx context.Context, check thunderdome.OrgSSODomainCheck, ok bool) error
	UnsubscribedOrganizations(ctx context.Context) ([]string, error)
	ReleaseUnsubscribed(ctx context.Context, orgID string) ([]string, error)
}

// Runner checks verified domains still have their DNS record, and where subscriptions are on, turns off the SSO of
// organizations whose subscription lapsed
type Runner struct {
	Store                RunnerStore
	Resolver             TXTResolver
	Logger               *otelzap.Logger
	SubscriptionsEnabled bool
	// Disconnect closes the connections of users whose sessions were ended
	Disconnect func(userIDs []string)
	// Forget drops an organization's cached identity provider
	Forget func(orgID string)
}

// runInterval is how often due checks are looked for, they come due every OrgSSODomainRecheckInterval
const runInterval = time.Hour

// Run checks what is due, now and then, until the context ends
func (r *Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(runInterval)
	defer ticker.Stop()

	for {
		r.RunOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunOnce checks the domains that are due and the subscriptions of organizations with SSO. One that fails doesn't
// keep the others from being checked.
func (r *Runner) RunOnce(ctx context.Context) {
	logger := r.Logger.Ctx(ctx)

	if r.SubscriptionsEnabled {
		orgs, err := r.Store.UnsubscribedOrganizations(ctx)
		if err != nil {
			logger.Error("org sso unsubscribed list error", zap.Error(err))
		}
		for _, orgID := range orgs {
			revoked, err := r.Store.ReleaseUnsubscribed(ctx, orgID)
			if err != nil {
				logger.Error("org sso release unsubscribed error", zap.Error(err), zap.String("organization_id", orgID))
				continue
			}
			logger.Info("org sso turned off for lapsed subscription", zap.String("organization_id", orgID))
			if r.Forget != nil {
				r.Forget(orgID)
			}
			if r.Disconnect != nil {
				r.Disconnect(revoked)
			}
		}
	}

	checks, err := r.Store.DomainsDueForCheck(ctx, time.Now().Add(-thunderdome.OrgSSODomainRecheckInterval))
	if err != nil {
		logger.Error("org sso domains due error", zap.Error(err))
		return
	}
	for _, check := range checks {
		if ctx.Err() != nil {
			return
		}
		ok, err := DomainHasRecord(ctx, r.Resolver, check.Domain, check.Token)
		if err != nil {
			// DNS couldn't be asked, which says nothing about the record, so it is tried again next time
			logger.Warn("org sso domain check lookup error", zap.Error(err), zap.String("domain", check.Domain),
				zap.String("organization_id", check.OrganizationID))
			continue
		}
		if err := r.Store.RecordDomainCheck(ctx, check, ok); err != nil {
			logger.Error("org sso domain check record error", zap.Error(err), zap.String("domain", check.Domain),
				zap.String("organization_id", check.OrganizationID))
			continue
		}
		if !ok {
			logger.Warn("org sso domain is missing its verification record", zap.String("domain", check.Domain),
				zap.String("organization_id", check.OrganizationID))
		}
	}
}
