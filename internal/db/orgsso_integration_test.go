package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/apikey"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const testIssuer = "https://idp.example.test"

// orgSSOFixture is an organization with SSO on for example.org, tested, with an admin who has MFA
type orgSSOFixture struct {
	d       *db.Service
	sso     *orgsso.Service
	auth    *auth.Service
	keys    *apikey.Service
	orgID   string
	adminID string
	version int
}

func newOrgSSOFixture(t *testing.T) *orgSSOFixture {
	t.Helper()
	d := testDB(t)
	ctx := context.Background()
	f := &orgSSOFixture{
		d:    d,
		sso:  &orgsso.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "integration-test-key"},
		auth: &auth.Service{DB: d.DB, Logger: d.Logger, AESHashkey: "integration-test-key", OrgSSOEnabled: true},
		keys: &apikey.Service{DB: d.DB, Logger: d.Logger, OrgSSOEnabled: true},
	}
	f.orgID = insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('sso') RETURNING id`)
	f.adminID = insertAccount(t, d, "admin@example.org")
	f.exec(t, `UPDATE thunderdome.auth_credential SET mfa_enabled = true WHERE user_id = $1`, f.adminID)
	f.exec(t, `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
		f.orgID, f.adminID)

	cfg, err := f.sso.SaveConfig(ctx, f.orgID, f.adminID, testIssuer, "client", "secret")
	require.NoError(t, err)
	f.version = cfg.Version
	f.verifyDomain(t, f.orgID, "example.org")
	require.NoError(t, f.sso.RecordTest(ctx, f.orgID, f.adminID, f.version))
	_, err = f.sso.SetStatus(ctx, f.orgID, f.adminID, true, false, "", false)
	require.NoError(t, err)

	return f
}

func (f *orgSSOFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	_, err := f.d.DB.Exec(query, args...)
	require.NoError(t, err)
}

func (f *orgSSOFixture) verifyDomain(t *testing.T, orgID string, domain string) {
	t.Helper()
	ctx := context.Background()
	dm, err := f.sso.AddDomain(ctx, orgID, f.adminID, domain)
	require.NoError(t, err)
	_, err = f.sso.MarkDomainVerified(ctx, orgID, dm.ID, f.adminID)
	require.NoError(t, err)
}

func (f *orgSSOFixture) enforce(t *testing.T) []string {
	t.Helper()
	revoked, err := f.sso.SetStatus(context.Background(), f.orgID, f.adminID, true, true, f.adminID, false)
	require.NoError(t, err)
	return revoked
}

func assertion(sub string, email string) thunderdome.OrgSSOAssertion {
	return thunderdome.OrgSSOAssertion{Issuer: testIssuer, Subject: sub, Email: email, EmailVerified: true, Name: sub}
}

func TestOrgSSOProvisioning(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()

	t.Run("makes a viewer account for a verified domain", func(t *testing.T) {
		user, sessionID, provisioned, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-new", "New@Example.org"), true, false)
		require.NoError(t, err)
		assert.True(t, provisioned)
		assert.Equal(t, "new@example.org", user.Email)
		assert.True(t, user.Verified)

		var role string
		require.NoError(t, f.d.DB.QueryRow(`SELECT role FROM thunderdome.organization_user
			WHERE organization_id = $1 AND user_id = $2`, f.orgID, user.ID).Scan(&role))
		assert.Equal(t, thunderdome.EntityViewerUserType, role, "the lowest organization role")

		sessionUser, err := f.auth.GetSessionUserByID(ctx, sessionID)
		require.NoError(t, err)
		assert.Equal(t, f.orgID, sessionUser.SSOOrganizationID)

		again, _, provisioned, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-new", "changed@example.org"), true, false)
		require.NoError(t, err)
		assert.False(t, provisioned)
		assert.Equal(t, user.ID, again.ID, "the identity is its subject, not its email")
	})

	refusals := []struct {
		name      string
		version   int
		assertion thunderdome.OrgSSOAssertion
		confirmed bool
		want      error
	}{
		{"unverified domain", 0, assertion("sub-a", "person@other.org"), true, thunderdome.ErrOrgSSODomainNotAllowed},
		{"subdomain of a verified domain", 0, assertion("sub-b", "person@sub.example.org"), true,
			thunderdome.ErrOrgSSODomainNotAllowed},
		{"no email", 0, assertion("sub-c", ""), true, thunderdome.ErrOrgSSODomainNotAllowed},
		{"email not confirmed", 0, assertion("sub-d", "fresh@example.org"), false, thunderdome.ErrOrgSSOEmailUnconfirmed},
		{"email of another account", 0, assertion("sub-e", "ADMIN@example.org"), true, thunderdome.ErrOrgSSOAccountExists},
		{"empty subject", 0, assertion("", "empty@example.org"), true, thunderdome.ErrOrgSSOFlowInvalid},
		{"configuration changed since the flow started", 1000, assertion("sub-f", "stale@example.org"), true,
			thunderdome.ErrOrgSSOUnavailable},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			version := f.version
			if tt.version != 0 {
				version = tt.version
			}
			_, _, _, err := f.sso.Login(ctx, f.orgID, version, tt.assertion, tt.confirmed, false)
			assert.ErrorIs(t, err, tt.want)
		})
	}

	t.Run("unconfirmed email of another account doesn't say it exists", func(t *testing.T) {
		_, _, _, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-g", "admin@example.org"), false, false)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOEmailUnconfirmed)
	})

	t.Run("subject from an issuer that isn't the organization's", func(t *testing.T) {
		a := assertion("sub-new", "new@example.org")
		a.Issuer = "https://other-idp.example.test"
		_, _, _, err := f.sso.Login(ctx, f.orgID, f.version, a, true, true)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOFlowInvalid)
	})

	t.Run("another organization can't sign in the identity", func(t *testing.T) {
		otherOrg := insertID(t, f.d, `INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)
		_, _, _, err := f.sso.Login(ctx, otherOrg, 1, assertion("sub-new", "new@example.org"), true, false)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOUnavailable)
	})

	t.Run("a removed member signs in to their own account without rejoining", func(t *testing.T) {
		user, sessionID, _, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-removed", "removed@example.org"), true, false)
		require.NoError(t, err)
		f.exec(t, `DELETE FROM thunderdome.organization_user WHERE organization_id = $1 AND user_id = $2`, f.orgID, user.ID)
		revoked, err := f.sso.RevokeMemberAccess(ctx, f.orgID, user.ID, f.adminID)
		require.NoError(t, err)
		assert.True(t, revoked)

		_, err = f.auth.GetSessionUserByID(ctx, sessionID)
		assert.Error(t, err, "the SSO session ends with the membership")
		again, _, provisioned, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-removed", "removed@example.org"), true, false)
		require.NoError(t, err)
		assert.False(t, provisioned)
		assert.Equal(t, user.ID, again.ID)
		var member bool
		require.NoError(t, f.d.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM thunderdome.organization_user
			WHERE organization_id = $1 AND user_id = $2)`, f.orgID, user.ID).Scan(&member))
		assert.False(t, member, "signing in doesn't make them a member again")
	})

	t.Run("a disabled account isn't signed in", func(t *testing.T) {
		user, _, _, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-disabled", "disabled@example.org"), true, false)
		require.NoError(t, err)
		f.exec(t, `UPDATE thunderdome.users SET disabled = true WHERE id = $1`, user.ID)
		_, _, _, err = f.sso.Login(ctx, f.orgID, f.version, assertion("sub-disabled", "disabled@example.org"), true, false)
		assert.EqualError(t, err, "USER_DISABLED")
	})
}

func TestOrgSSOLink(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()
	userID := insertAccount(t, f.d, "linker@example.org")

	t.Run("refusals", func(t *testing.T) {
		tests := []struct {
			name      string
			assertion thunderdome.OrgSSOAssertion
			confirmed bool
			want      error
		}{
			{"another email", assertion("sub-link", "someone@example.org"), true, thunderdome.ErrOrgSSOEmailMismatch},
			{"not confirmed", assertion("sub-link", "linker@example.org"), false, thunderdome.ErrOrgSSOEmailUnconfirmed},
		}
		t.Run("a link mailed to another address proves nothing", func(t *testing.T) {
			err := f.sso.Link(ctx, f.orgID, f.version, userID, assertion("sub-link", "linker@example.org"), false,
				"someone@example.org")
			assert.ErrorIs(t, err, thunderdome.ErrOrgSSOEmailUnconfirmed)
		})
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				assert.ErrorIs(t, f.sso.Link(ctx, f.orgID, f.version, userID, tt.assertion, tt.confirmed, ""), tt.want)
			})
		}
	})

	require.NoError(t, f.sso.Link(ctx, f.orgID, f.version, userID, assertion("sub-link", "Linker@example.org"), true, ""))
	require.NoError(t, f.sso.Link(ctx, f.orgID, f.version, userID, assertion("sub-link", "linker@example.org"), true, ""),
		"linking again is a no-op")

	user, _, provisioned, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-link", "linker@example.org"), true, false)
	require.NoError(t, err)
	assert.False(t, provisioned)
	assert.Equal(t, userID, user.ID)

	t.Run("an identity links one account", func(t *testing.T) {
		other := insertAccount(t, f.d, "second@example.org")
		err := f.sso.Link(ctx, f.orgID, f.version, other, assertion("sub-link", "second@example.org"), true, "")
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOIdentityTaken)
	})

	t.Run("an account links one identity per organization", func(t *testing.T) {
		err := f.sso.Link(ctx, f.orgID, f.version, userID, assertion("sub-link-2", "linker@example.org"), true, "")
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOIdentityTaken)
	})

	t.Run("signing up again with a linked email is told it exists", func(t *testing.T) {
		exists, err := f.sso.EmailHasIdentity(ctx, "LINKER@example.org")
		require.NoError(t, err)
		assert.True(t, exists)
	})
}

func TestOrgSSOLinkRenamedDomain(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()
	f.verifyDomain(t, f.orgID, "renamed.org")
	jane := insertAccount(t, f.d, "jane@example.org")
	insertAccount(t, f.d, "taken@renamed.org")
	outside := insertAccount(t, f.d, "outside@elsewhere.org")

	t.Run("refusals", func(t *testing.T) {
		tests := []struct {
			name      string
			userID    string
			assertion thunderdome.OrgSSOAssertion
			mailbox   string
			want      error
		}{
			{"the new address is another account's", jane, assertion("sub-jane", "Taken@renamed.org"),
				"jane@example.org", thunderdome.ErrOrgSSOEmailMismatch},
			{"another address in the account's own domain", jane, assertion("sub-jane", "janet@example.org"),
				"jane@example.org", thunderdome.ErrOrgSSOEmailMismatch},
			{"the new address is outside the verified domains", jane, assertion("sub-jane", "jane@elsewhere.org"),
				"jane@example.org", thunderdome.ErrOrgSSOEmailMismatch},
			{"the account's address is outside the verified domains", outside,
				assertion("sub-outside", "outside@renamed.org"), "outside@elsewhere.org", thunderdome.ErrOrgSSOEmailMismatch},
			{"the provider verifying the new address isn't enough", jane, assertion("sub-jane", "jane@renamed.org"),
				"", thunderdome.ErrOrgSSOAccountEmailUnconfirmed},
			{"proving the new address isn't enough", jane, assertion("sub-jane", "jane@renamed.org"),
				"jane@renamed.org", thunderdome.ErrOrgSSOAccountEmailUnconfirmed},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := f.sso.Link(ctx, f.orgID, f.version, tt.userID, tt.assertion, true, tt.mailbox)
				assert.ErrorIs(t, err, tt.want)
			})
		}
		var identities int
		require.NoError(t, f.d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.auth_identity WHERE user_id = $1`,
			jane).Scan(&identities))
		assert.Zero(t, identities)
	})

	t.Run("an account links its identity at the organization's other domain once its own address is proved", func(t *testing.T) {
		require.NoError(t, f.sso.Link(ctx, f.orgID, f.version, jane, assertion("sub-jane", "jane@renamed.org"), false,
			"Jane@example.org"))
		user, _, provisioned, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-jane", "jane@renamed.org"), true, false)
		require.NoError(t, err)
		assert.False(t, provisioned)
		assert.Equal(t, jane, user.ID)
		assert.Equal(t, "jane@example.org", user.Email, "the account keeps its own address")

		exists, err := f.sso.EmailHasIdentity(ctx, "jane@renamed.org")
		require.NoError(t, err)
		assert.True(t, exists, "the new address can't sign up another account")
	})
}

func TestOrgSSODomains(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()
	otherOrg := insertID(t, f.d, `INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)

	_, err := f.sso.AddDomain(ctx, otherOrg, f.adminID, "example.org")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSODomainClaimed, "a verified domain belongs to one organization")

	_, err = f.sso.AddDomain(ctx, f.orgID, f.adminID, "gmail.com")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSODomainPublic)

	_, err = f.sso.AddDomain(ctx, f.orgID, f.adminID, "example.org")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSODomainExists)

	route, err := f.sso.RouteEmail(ctx, "someone@EXAMPLE.org")
	require.NoError(t, err)
	require.NotNil(t, route)
	assert.Equal(t, f.orgID, route.OrganizationID)
	assert.False(t, route.Required)

	t.Run("a failing domain stops routing and provisioning", func(t *testing.T) {
		f.exec(t, `UPDATE thunderdome.org_sso_domain SET failing_since = NOW() WHERE domain = 'example.org'`)
		defer f.exec(t, `UPDATE thunderdome.org_sso_domain SET failing_since = NULL WHERE domain = 'example.org'`)

		route, err := f.sso.RouteEmail(ctx, "someone@example.org")
		require.NoError(t, err)
		assert.Nil(t, route)
		_, _, _, err = f.sso.Login(ctx, f.orgID, f.version, assertion("sub-failing", "failing@example.org"), true, false)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSODomainNotAllowed)
	})
}

func TestOrgSSOEnforcement(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()
	member := insertAccount(t, f.d, "member@example.org")
	outsider := insertAccount(t, f.d, "outsider@elsewhere.org")

	memberSession, err := f.auth.CreateSession(ctx, member, true)
	require.NoError(t, err, "signing in another way is fine until SSO is required")
	memberKey, err := f.keys.GenerateAPIKey(ctx, member, "before", "")
	require.NoError(t, err)
	ssoUser, ssoSession, _, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-sso", "sso@example.org"), true, false)
	require.NoError(t, err)
	ssoKey, err := f.keys.GenerateAPIKey(ctx, ssoUser.ID, "through sso", f.orgID)
	require.NoError(t, err)

	revoked := f.enforce(t)
	assert.Contains(t, revoked, member, "sessions that didn't come through SSO end")
	assert.NotContains(t, revoked, ssoUser.ID)

	t.Run("existing sessions and keys of other sign ins stop working", func(t *testing.T) {
		_, err := f.auth.GetSessionUserByID(ctx, memberSession)
		assert.Error(t, err)
		_, err = f.keys.GetAPIKeyUser(ctx, memberKey.Key)
		assert.Error(t, err)
	})

	t.Run("SSO sessions and keys keep working", func(t *testing.T) {
		_, err := f.auth.GetSessionUserByID(ctx, ssoSession)
		assert.NoError(t, err)
		_, err = f.keys.GetAPIKeyUser(ctx, ssoKey.Key)
		assert.NoError(t, err)
	})

	t.Run("other sign ins are refused", func(t *testing.T) {
		_, err := f.auth.CreateSession(ctx, member, true)
		assert.ErrorIs(t, err, thunderdome.ErrSSORequired)

		// an account SSO made is refused too, even with an email outside the domain
		f.exec(t, `UPDATE thunderdome.users SET email = 'moved@elsewhere.org' WHERE id = $1`, ssoUser.ID)
		_, err = f.auth.CreateSession(ctx, ssoUser.ID, true)
		assert.ErrorIs(t, err, thunderdome.ErrSSORequired)
		f.exec(t, `UPDATE thunderdome.users SET email = 'sso@example.org' WHERE id = $1`, ssoUser.ID)

		link, err := f.auth.CreateMagicLink(ctx, "member@example.org", false)
		require.NoError(t, err)
		assert.Nil(t, link, "no magic link is sent")

		_, _, err = f.auth.UserResetRequest(ctx, "member@example.org")
		assert.ErrorIs(t, err, thunderdome.ErrSSORequired)

		// a right password is told apart from a wrong one only by whoever knows it, so they can be offered linking
		hash, err := db.HashSaltPassword("secret123")
		require.NoError(t, err)
		f.exec(t, `UPDATE thunderdome.auth_credential SET password = $2 WHERE user_id = $1`, member, hash)
		_, _, _, err = f.auth.AuthUser(ctx, "member@example.org", "secret123")
		var required *thunderdome.SSORequiredError
		require.ErrorAs(t, err, &required)
		assert.Equal(t, member, required.UserID)
		assert.Equal(t, "member@example.org", required.Email)
		_, _, _, err = f.auth.AuthUser(ctx, "member@example.org", "wrong")
		assert.NotErrorAs(t, err, &required)
	})

	t.Run("the break glass admin still signs in", func(t *testing.T) {
		_, err := f.auth.CreateSession(ctx, f.adminID, true)
		assert.NoError(t, err)
	})

	t.Run("the break glass admin loses the exemption without MFA", func(t *testing.T) {
		f.exec(t, `UPDATE thunderdome.auth_credential SET mfa_enabled = false WHERE user_id = $1`, f.adminID)
		defer f.exec(t, `UPDATE thunderdome.auth_credential SET mfa_enabled = true WHERE user_id = $1`, f.adminID)
		_, err := f.auth.CreateSession(ctx, f.adminID, true)
		assert.ErrorIs(t, err, thunderdome.ErrSSORequired)
	})

	t.Run("people outside the domain are unaffected", func(t *testing.T) {
		_, err := f.auth.CreateSession(ctx, outsider, true)
		assert.NoError(t, err)
	})

	t.Run("enforcement needs a break glass admin with MFA", func(t *testing.T) {
		_, err := f.sso.SetStatus(ctx, f.orgID, f.adminID, true, true, "", false)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOBreakGlassInvalid)
		_, err = f.sso.SetStatus(ctx, f.orgID, f.adminID, true, true, member, false)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOBreakGlassInvalid, "not an organization admin")
	})

	t.Run("two organizations requiring the same account refuse it", func(t *testing.T) {
		otherOrg := insertID(t, f.d, `INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)
		f.exec(t, `INSERT INTO thunderdome.org_sso_config (organization_id, issuer_url, client_id, client_secret,
				secret_version, version, tested_version, enabled, enforced)
				VALUES ($1, 'https://idp2.example.test', 'c', 'x', 1, 1, 1, true, true)`, otherOrg)
		f.exec(t, `INSERT INTO thunderdome.auth_identity (user_id, provider, sub, email, verified, issuer)
				VALUES ($1, 'org:' || $2, 'other-sub', 'sso@example.org', true, 'https://idp2.example.test')`,
			ssoUser.ID, otherOrg)
		defer f.exec(t, `DELETE FROM thunderdome.org_sso_config WHERE organization_id = $1`, otherOrg)

		_, err := f.auth.GetSessionUserByID(ctx, ssoSession)
		assert.Error(t, err, "a session through one is refused by the other")
	})

	t.Run("turning SSO off ends the sessions it gave and keeps its keys", func(t *testing.T) {
		revoked, err := f.sso.SetStatus(ctx, f.orgID, f.adminID, false, false, "", false)
		require.NoError(t, err)
		assert.Contains(t, revoked, ssoUser.ID)
		_, err = f.auth.GetSessionUserByID(ctx, ssoSession)
		assert.Error(t, err)
		_, err = f.keys.GetAPIKeyUser(ctx, ssoKey.Key)
		assert.NoError(t, err, "keys are only revoked when asked")

		_, err = f.auth.CreateSession(ctx, member, true)
		assert.NoError(t, err, "nothing is required once it is off")
	})
}

func TestOrgSSOConfigRules(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()

	_, err := f.sso.SaveConfig(ctx, f.orgID, f.adminID, "https://another.example.test", "client", "new-secret")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSODisableFirst, "the issuer can't change while SSO is on")

	_, err = f.sso.SaveConfig(ctx, f.orgID, f.adminID, testIssuer, "another-client", "")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSODisableFirst, "the client can't change while SSO is on")

	cfg, err := f.sso.SaveConfig(ctx, f.orgID, f.adminID, testIssuer, "client", "rotated")
	require.NoError(t, err)
	assert.True(t, cfg.Enabled, "replacing the secret keeps SSO on")

	provider, err := f.sso.GetProviderConfig(ctx, f.orgID)
	require.NoError(t, err)
	assert.Equal(t, "rotated", provider.ClientSecret)
	var stored string
	require.NoError(t, f.d.DB.QueryRow(`SELECT client_secret FROM thunderdome.org_sso_config WHERE organization_id = $1`,
		f.orgID).Scan(&stored))
	assert.NotContains(t, stored, "rotated", "the secret is sealed")

	wrongKey := &orgsso.Service{DB: f.d.DB, Logger: f.d.Logger, AESHashKey: "another-key"}
	_, err = wrongKey.GetProviderConfig(ctx, f.orgID)
	assert.Error(t, err, "and can't be opened with another key")

	_, err = f.sso.SetStatus(ctx, f.orgID, f.adminID, false, false, "", false)
	require.NoError(t, err)
	cfg, err = f.sso.SaveConfig(ctx, f.orgID, f.adminID, testIssuer, "another-client", "")
	require.NoError(t, err)
	assert.False(t, cfg.Tested, "a changed client must be tested again")
	_, err = f.sso.SetStatus(ctx, f.orgID, f.adminID, true, false, "", false)
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSONotTested)

	assert.ErrorIs(t, f.sso.RecordTest(ctx, f.orgID, f.adminID, cfg.Version-1), thunderdome.ErrOrgSSOFlowInvalid,
		"a test of an older configuration doesn't count")

	_, err = f.sso.SaveConfig(ctx, f.orgID, f.adminID, "https://another.example.test", "another-client", "")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSOSecretRequired, "a new issuer never gets the previous one's secret")
	cfg, err = f.sso.SaveConfig(ctx, f.orgID, f.adminID, "https://another.example.test", "another-client", "new-secret")
	require.NoError(t, err)
	assert.Equal(t, "https://another.example.test", cfg.IssuerURL)
	assert.False(t, cfg.Tested, "a new issuer must be tested")
}

func TestOrgSSOIssuerMove(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()
	const newIssuer = "https://new-idp.example.test"

	moving, _, _, err := f.sso.Login(ctx, f.orgID, f.version, assertion("old-sub", "moving@example.org"), true, false)
	require.NoError(t, err)
	other, _, _, err := f.sso.Login(ctx, f.orgID, f.version, assertion("other-old-sub", "other@example.org"), true, false)
	require.NoError(t, err)
	linker := insertAccount(t, f.d, "linker@example.org")
	require.NoError(t, f.sso.Link(ctx, f.orgID, f.version, linker, assertion("linker-old-sub", "linker@example.org"), true, ""))

	_, err = f.sso.SetStatus(ctx, f.orgID, f.adminID, false, false, "", false)
	require.NoError(t, err)
	cfg, err := f.sso.SaveConfig(ctx, f.orgID, f.adminID, newIssuer, "client", "new-secret")
	require.NoError(t, err)
	require.NoError(t, f.sso.RecordTest(ctx, f.orgID, f.adminID, cfg.Version))
	_, err = f.sso.SetStatus(ctx, f.orgID, f.adminID, true, false, "", false)
	require.NoError(t, err)
	moved := func(sub string, email string) thunderdome.OrgSSOAssertion {
		a := assertion(sub, email)
		a.Issuer = newIssuer
		return a
	}

	t.Run("the previous issuer's identities no longer sign in", func(t *testing.T) {
		_, _, _, err := f.sso.Login(ctx, f.orgID, cfg.Version, assertion("old-sub", "moving@example.org"), true, true)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOFlowInvalid)
	})

	t.Run("the provider verifying the email isn't enough to move", func(t *testing.T) {
		_, _, _, err := f.sso.Login(ctx, f.orgID, cfg.Version, moved("new-sub", "moving@example.org"), true, false)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOEmailUnconfirmed)
	})

	t.Run("the opened emailed link moves the identity to the same account", func(t *testing.T) {
		user, _, provisioned, err := f.sso.Login(ctx, f.orgID, cfg.Version, moved("new-sub", "Moving@example.org"), true, true)
		require.NoError(t, err)
		assert.False(t, provisioned)
		assert.Equal(t, moving.ID, user.ID)

		var sub, issuer string
		require.NoError(t, f.d.DB.QueryRow(`SELECT sub, issuer FROM thunderdome.auth_identity
			WHERE user_id = $1 AND provider = 'org:' || $2`, moving.ID, f.orgID).Scan(&sub, &issuer))
		assert.Equal(t, "new-sub", sub)
		assert.Equal(t, newIssuer, issuer)

		again, _, _, err := f.sso.Login(ctx, f.orgID, cfg.Version, moved("new-sub", "moving@example.org"), true, false)
		require.NoError(t, err)
		assert.Equal(t, moving.ID, again.ID, "once moved it signs in like any identity")
	})

	t.Run("an identity is never moved to another email's account", func(t *testing.T) {
		_, _, _, err := f.sso.Login(ctx, f.orgID, cfg.Version, moved("other-old-sub", "someone@example.org"), true, true)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOIdentityTaken, "the same subject at the new issuer isn't the account")
		var issuer string
		require.NoError(t, f.d.DB.QueryRow(`SELECT issuer FROM thunderdome.auth_identity
			WHERE user_id = $1 AND provider = 'org:' || $2`, other.ID, f.orgID).Scan(&issuer))
		assert.Equal(t, testIssuer, issuer)
	})

	t.Run("an email outside the verified domains isn't moved", func(t *testing.T) {
		f.exec(t, `UPDATE thunderdome.users SET email = 'other@elsewhere.org' WHERE id = $1`, other.ID)
		_, _, _, err := f.sso.Login(ctx, f.orgID, cfg.Version, moved("other-new-sub", "other@elsewhere.org"), true, true)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSODomainNotAllowed)
	})

	t.Run("a linked account relinks from its own session", func(t *testing.T) {
		require.NoError(t, f.sso.Link(ctx, f.orgID, cfg.Version, linker, moved("linker-new-sub", "linker@example.org"), true, ""))
		user, _, _, err := f.sso.Login(ctx, f.orgID, cfg.Version, moved("linker-new-sub", "linker@example.org"), true, false)
		require.NoError(t, err)
		assert.Equal(t, linker, user.ID)
	})

	t.Run("an account linked to the previous provider can get a link pass, one linked to this one can't", func(t *testing.T) {
		renamed := insertAccount(t, f.d, "renamed@example.org")
		f.exec(t, `INSERT INTO thunderdome.auth_identity (user_id, provider, sub, email, verified, issuer)
			VALUES ($1, 'org:' || $2, 'renamed-old-sub', 'renamed@example.org', true, $3)`, renamed, f.orgID, testIssuer)
		issued, err := f.sso.CreateLinkPass(ctx, "renamed-pass", renamed, f.orgID, false)
		require.NoError(t, err)
		assert.True(t, issued)

		issued, err = f.sso.CreateLinkPass(ctx, "linker-pass", linker, f.orgID, false)
		require.NoError(t, err)
		assert.False(t, issued)
	})
}

func TestOrgSSOLinkPass(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()
	member := insertAccount(t, f.d, "member@example.org")
	insertAccount(t, f.d, "outsider@elsewhere.org")
	linked, _, _, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-linked", "linked@example.org"), true, false)
	require.NoError(t, err)

	count, err := f.sso.CountUnlinked(ctx, f.orgID)
	require.NoError(t, err)
	assert.Equal(t, 2, count, "the admin and the member, not the outsider nor the linked account")

	issued, err := f.sso.CreateLinkPass(ctx, "pass-1", linked.ID, f.orgID, false)
	require.NoError(t, err)
	assert.False(t, issued, "an account already linked signs in through SSO")

	issued, err = f.sso.CreateLinkPass(ctx, "pass-1", member, f.orgID, true)
	require.NoError(t, err)
	require.True(t, issued)

	_, err = f.sso.ConsumeLinkPass(ctx, "pass-1")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSOLinkPassInvalid, "not before the passcode")
	pass, err := f.sso.GetLinkPass(ctx, "pass-1")
	require.NoError(t, err)
	assert.Equal(t, &thunderdome.OrgSSOLinkPass{UserID: member, OrganizationID: f.orgID, MFAPending: true}, pass)

	require.NoError(t, f.sso.ClearLinkPassMFA(ctx, "pass-1"))
	pass, err = f.sso.ConsumeLinkPass(ctx, "pass-1")
	require.NoError(t, err)
	assert.Equal(t, member, pass.UserID)
	_, err = f.sso.ConsumeLinkPass(ctx, "pass-1")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSOLinkPassInvalid, "a pass works once")

	t.Run("a new pass replaces the account's last", func(t *testing.T) {
		_, err := f.sso.CreateLinkPass(ctx, "pass-2", member, f.orgID, false)
		require.NoError(t, err)
		_, err = f.sso.CreateLinkPass(ctx, "pass-3", member, f.orgID, false)
		require.NoError(t, err)
		_, err = f.sso.GetLinkPass(ctx, "pass-2")
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOLinkPassInvalid)
	})

	t.Run("an expired pass is refused", func(t *testing.T) {
		f.exec(t, `UPDATE thunderdome.org_sso_link_pass SET expire_date = NOW() - INTERVAL '1 second'`)
		_, err := f.sso.ConsumeLinkPass(ctx, "pass-3")
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOLinkPassInvalid)
	})

	t.Run("turning SSO off drops passes", func(t *testing.T) {
		_, err := f.sso.CreateLinkPass(ctx, "pass-4", member, f.orgID, false)
		require.NoError(t, err)
		_, err = f.sso.SetStatus(ctx, f.orgID, f.adminID, false, false, "", false)
		require.NoError(t, err)
		_, err = f.sso.GetLinkPass(ctx, "pass-4")
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOLinkPassInvalid)
	})
}

func TestOrgSSODisableRevokesKeysWhenAsked(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()
	user, _, _, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-key", "key@example.org"), true, false)
	require.NoError(t, err)
	ssoKey, err := f.keys.GenerateAPIKey(ctx, user.ID, "through sso", f.orgID)
	require.NoError(t, err)
	ownKey, err := f.keys.GenerateAPIKey(ctx, user.ID, "own", "")
	require.NoError(t, err)

	_, err = f.sso.SetStatus(ctx, f.orgID, f.adminID, false, false, "", true)
	require.NoError(t, err)

	_, err = f.keys.GetAPIKeyUser(ctx, ssoKey.Key)
	assert.Error(t, err, "keys made through SSO are revoked")
	_, err = f.keys.GetAPIKeyUser(ctx, ownKey.Key)
	assert.NoError(t, err, "others are kept")
	var events int
	require.NoError(t, f.d.DB.QueryRow(`SELECT count(*) FROM thunderdome.org_sso_audit
		WHERE organization_id = $1 AND event = $2`, f.orgID, thunderdome.OrgSSOEventKeysRevoked).Scan(&events))
	assert.Equal(t, 1, events)
}

func TestOrgSSOFlowsAreSingleUse(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()

	flow := thunderdome.OrgSSOFlow{
		OrganizationID: f.orgID, Purpose: thunderdome.OrgSSOPurposeLogin, ConfigVersion: f.version,
		Nonce: "nonce", CodeVerifier: "verifier",
	}
	require.NoError(t, f.sso.CreateFlow(ctx, "state-1", flow))
	got, err := f.sso.ConsumeFlow(ctx, "state-1")
	require.NoError(t, err)
	assert.Equal(t, &flow, got)
	_, err = f.sso.ConsumeFlow(ctx, "state-1")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSOFlowInvalid, "state is replayed")

	require.NoError(t, f.sso.CreateFlow(ctx, "state-2", flow))
	f.exec(t, `UPDATE thunderdome.org_sso_flow SET expire_date = NOW() - INTERVAL '1 second'`)
	_, err = f.sso.ConsumeFlow(ctx, "state-2")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSOFlowInvalid, "state expired")

	pending := thunderdome.OrgSSOPending{
		OrganizationID: f.orgID, Purpose: thunderdome.OrgSSOPurposeLogin, ConfigVersion: f.version,
		Assertion: assertion("sub-pending", "pending@example.org"),
	}
	sent, err := f.sso.CreatePending(ctx, "token-1", "browser-1", pending)
	require.NoError(t, err)
	assert.True(t, sent)
	sent, err = f.sso.CreatePending(ctx, "token-2", "browser-2", pending)
	require.NoError(t, err)
	assert.False(t, sent, "one email per address in a while")

	_, err = f.sso.ConsumePending(ctx, "token-1", "another-browser")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSOConfirmationInvalid)
	_, err = f.sso.ConsumePending(ctx, "token-1", "browser-1")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSOConfirmationInvalid, "a token opened in another browser is spent")

	f.exec(t, `DELETE FROM thunderdome.org_sso_pending`)
	_, err = f.sso.CreatePending(ctx, "token-3", "browser-3", pending)
	require.NoError(t, err)
	got2, err := f.sso.ConsumePending(ctx, "token-3", "browser-3")
	require.NoError(t, err)
	assert.Equal(t, "pending@example.org", got2.Assertion.Email)
	assert.Equal(t, "pending@example.org", got2.Mailbox, "the link went to the asserted address")
	assert.False(t, got2.Assertion.EmailVerified, "a pending sign in is confirmed by its link, not kept as verified")
	_, err = f.sso.ConsumePending(ctx, "token-3", "browser-3")
	assert.ErrorIs(t, err, thunderdome.ErrOrgSSOConfirmationInvalid)

	t.Run("a link mailed to the account's own address says so", func(t *testing.T) {
		pending.Mailbox = "Account@example.org"
		sent, err := f.sso.CreatePending(ctx, "token-4", "browser-4", pending)
		require.NoError(t, err)
		assert.True(t, sent, "the limit is per mailbox, not per asserted address")
		sent, err = f.sso.CreatePending(ctx, "token-5", "browser-5", pending)
		require.NoError(t, err)
		assert.False(t, sent)

		got, err := f.sso.ConsumePending(ctx, "token-4", "browser-4")
		require.NoError(t, err)
		assert.Equal(t, "account@example.org", got.Mailbox)
		assert.Equal(t, "pending@example.org", got.Assertion.Email)
	})
}

func TestOrgSSOListOverview(t *testing.T) {
	f := newOrgSSOFixture(t)
	ctx := context.Background()

	// a second organization that sorts first, with SSO saved but never tested, and a domain still pending
	earlyOrg := insertID(t, f.d, `INSERT INTO thunderdome.organization (name) VALUES ('aaa') RETURNING id`)
	_, err := f.sso.SaveConfig(ctx, earlyOrg, f.adminID, "https://other.example.test", "client", "secret")
	require.NoError(t, err)
	_, err = f.sso.AddDomain(ctx, earlyOrg, f.adminID, "pending.example")
	require.NoError(t, err)

	// example.org has the admin already; add one linked member, one unlinked member, a guest and a disabled account
	linked := insertAccount(t, f.d, "linked@example.org")
	f.exec(t, `INSERT INTO thunderdome.auth_identity (user_id, provider, sub, email, verified, issuer)		VALUES ($1, 'org:' || $2, 'sub-linked', 'linked@example.org', true, $3)`, linked, f.orgID, testIssuer)
	insertAccount(t, f.d, "unlinked@example.org")
	guest := insertAccount(t, f.d, "guest@example.org")
	f.exec(t, `UPDATE thunderdome.users SET type = $2 WHERE id = $1`, guest, thunderdome.GuestUserType)
	off := insertAccount(t, f.d, "off@example.org")
	f.exec(t, `UPDATE thunderdome.users SET disabled = true WHERE id = $1`, off)
	f.exec(t, `UPDATE thunderdome.org_sso_config SET break_glass_user_id = $2 WHERE organization_id = $1`, f.orgID, f.adminID)

	list, count, err := f.sso.ListOverview(ctx, 10, 0)
	require.NoError(t, err)
	require.Equal(t, 2, count)
	require.Len(t, list, 2)

	assert.Equal(t, "aaa", list[0].OrganizationName, "ordered by name")
	assert.False(t, list[0].Enabled)
	assert.False(t, list[0].Tested)
	assert.Equal(t, 1, list[0].DomainsPending)
	assert.Equal(t, 0, list[0].DomainsVerified)

	sso := list[1]
	assert.Equal(t, f.orgID, sso.OrganizationID)
	assert.True(t, sso.Enabled)
	assert.True(t, sso.Tested)
	assert.Equal(t, 1, sso.DomainsVerified)
	assert.Equal(t, 1, sso.LinkedAccounts)
	assert.Equal(t, 2, sso.UnlinkedAccounts, "the admin and the unlinked member; not the guest or disabled account")
	assert.NotEmpty(t, sso.BreakGlassName)

	t.Run("pages and still counts every organization", func(t *testing.T) {
		page, total, err := f.sso.ListOverview(ctx, 1, 1)
		require.NoError(t, err)
		assert.Equal(t, 2, total)
		require.Len(t, page, 1)
		assert.Equal(t, f.orgID, page[0].OrganizationID)
	})
}
