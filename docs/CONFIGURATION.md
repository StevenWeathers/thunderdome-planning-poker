# Configuration

Thunderdome may be configured through environment variables or via a yaml file `config.yaml`
located in one of:

* `/etc/thunderdome/`
* `$HOME/.config/thunderdome/`
* Current working directory

## Table of Contents

- [Example yaml configuration file](#example-yaml-configuration-file)
- [Required configuration items](#required-configuration-items)
- [Database configuration](#database-configuration)
- [SMTP (Mail) server configuration](#smtp-mail-server-configuration)
- [Configure Admin Email](#configure-admin-email)
- [Authentication Configuration](#authentication-configuration)
  - [Basic Configuration](#basic-configuration)
  - [Authentication Types](#authentication-types)
    - [Normal Authentication](#normal-authentication)
    - [Header Authentication](#header-authentication)
    - [LDAP Authentication](#ldap-authentication)
    - [OpenID Connect Authentication](#openid-connect-authentication)
  - [OpenID Connect OAuth2 Configuration](#openid-connect-oauth2-configuration)
  - [LDAP Configuration](#ldap-configuration)
  - [Header auth Configuration](#header-auth-configuration)
  - [Google OAuth](#google-oauth)
  - [Email Magic Link Login](#email-magic-link-login)
  - [Require Verified Email](#require-verified-email)
  - [Passkey Login](#passkey-login)
  - [Organization SSO](#organization-sso)
- [HTTP Configuration](#http-configuration)
- [Logging](#logging)
- [Open Telemetry Tracing](#open-telemetry-tracing)
- [File storage](#file-storage)
  - [Moving images](#moving-images)
- [Running more than one instance](#running-more-than-one-instance)
- [Optional configuration items](#optional-configuration-items)
  - [Outbound webhooks](#outbound-webhooks)
  - [MCP server](#mcp-server)
  - [Uploaded avatars](#uploaded-avatars)
  - [Colors and logos](#colors-and-logos-for-projects-teams-organizations-and-departments)
  - [Avatar Service configuration](#avatar-service-configuration)

### Example yaml configuration file

```
http:
  domain: thunderdome.dev
db:
  host: localhost
  port: 5432
  user: thor
  pass: odinson
  name: thunderdome
```

## Required configuration items

For Thunderdome to work correctly the following configuration items are required:

You can validate the active configuration from the CLI before starting the server:

```bash
thunderdome config --validate
```

The validation command checks for missing values and security-sensitive defaults such as the application domain,
cookie hash key, AES hash key, and database credentials. It also validates authentication-provider specific required
settings when `auth.method` is set to `header`, `ldap`, or `oidc`.

| Option                | Environment Variable | Description                                                                                                                                                                  | Default Value     |
|-----------------------|----------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------|
| `http.domain`         | APP_DOMAIN           | The domain/base URL for this instance of Thunderdome. Used for functional cookies (guest and registered user sessions), WebSocket origin check, and creating URLs in emails. | thunderdome.dev   |
| `http.cookie_hashkey` | COOKIE_HASHKEY       | Secret used to sign cookies, including the sign-in cookie. Set your own: the default is public.                                                                              | strongest-avenger |
| `config.aes_hashkey`  | CONFIG_AES_HASHKEY   | Secret used to encrypt passcode fields (e.g. Game JoinCode, LeaderCode) and people's tokens for other tools. Set your own: the default is public.                              | therevengers      |

### Database configuration

Thunderdome uses a Postgres (15 is the minimum required version) database to store all data, the following
configuration options exist:

| Option                 | Environment Variable | Description                                                                  | Default Value |
|------------------------|----------------------|------------------------------------------------------------------------------|---------------|
| `db.host`              | DB_HOST              | Database host name.                                                          | db            |
| `db.port`              | DB_PORT              | Database port number.                                                        | 5432          |
| `db.user`              | DB_USER              | Database user id.                                                            | thor          |
| `db.pass`              | DB_PASS              | Database user password.                                                      | odinson       |
| `db.name`              | DB_NAME              | Database instance name.                                                      | thunderdome   |
| `db.sslmode`           | DB_SSLMODE           | Database SSL Mode (disable, allow, prefer, require, verify-ca, verify-full). | disable       |
| `db.max_open_conns`    | DB_MAX_OPEN_CONNS    | Max open db connections                                                      | 25            |
| `db.max_idle_conns`    | DB_MAX_IDLE_CONNS    | Max idle db connections in pool                                              | 25            |
| `db.conn_max_lifetime` | DB_CONN_MAX_LIFETIME | DB Connection max lifetime in minutes                                        | 5             |

### SMTP (Mail) server configuration

Thunderdome sends emails for user registration related activities, the following configuration options exist:

| Option                 | Environment Variable | Description                                                              | Default Value            |
|------------------------|----------------------|--------------------------------------------------------------------------|--------------------------|
| `smtp.enabled`         | SMTP_ENABLED         | Whether or not sending emails (e.g. welcome, forgot password) is enabled | true                     |
| `smtp.host`            | SMTP_HOST            | Smtp server hostname.                                                    | localhost                |
| `smtp.port`            | SMTP_PORT            | Smtp server port number.                                                 | 25                       |
| `smtp.user`            | SMTP_USER            | Smtp server user.                                                        |                          |
| `smtp.pass`            | SMTP_PASS            | Smtp server password.                                                    |                          |
| `smtp.secure`          | SMTP_SECURE          | Set to authenticate with the Smtp server.                                | true                     |
| `smtp.auth`            | SMTP_AUTH            | Auth method to use for smtp server                                       | PLAIN                    |
| `smtp.skip_tls_verify` | SMTP_SKIP_TLS_VERIFY | Set to true to skip TLS verification                                     | false                    |
| `smtp.sender`          | SMTP_SENDER          | From address in emails sent by Thunderdome.                              | no-reply@thunderdome.dev |

Characters other than letters, numbers and `- _ . @ +` are removed from email addresses entered for accounts, and
email is sent to the resulting address. For example `o'brien@example.com` becomes `obrien@example.com`. Invites
under OpenID Connect, or to the address of a Google user, keep the address as entered.

## Configure Admin Email

To grant Admin access to Thunderdome for the first Admin user create an account first, then set the `ADMIN_EMAIL`
environment variable or `admin.email` config file value. Upon the app starting up Thunderdome will read this value and
set that user as ADMIN role.

## Authentication Configuration

Thunderdome supports multiple authentication methods though only one primary authentication method can be selected.

### Basic Configuration

- **Option**: `auth.method`
- **Environment Variable**: `AUTH_METHOD`
- **Default Value**: `normal`
- **Possible Values**: `normal`, `header`, `ldap`, `oidc`
- **Description**: Specifies which authentication method to use for Thunderdome.

### Authentication Types

#### Normal Authentication
- **Type**: `normal`
- **Description**: Built-in username/password authentication system
- **Use Case**: Standard authentication for most deployments
- **Configuration**: Default option, requires no additional setup

Note: Additionally support for Google OAuth alongside the internal auth is available when normal authentication is enabled.
See the [Google OAuth section below](#google-oauth) for more details.

#### Header Authentication
- **Type**: `header`
- **Description**: Authentication based on HTTP headers
- **Use Case**: Integration with proxy services or systems that authenticate via headers
- **Configuration**: Requires additional header configuration (see [header auth section](#header-auth-configuration))

#### LDAP Authentication
- **Type**: `ldap`
- **Description**: Lightweight Directory Access Protocol integration
- **Use Case**: Enterprise environments using directory services
- **Configuration**: Requires LDAP server configuration (see [LDAP auth section](#ldap-configuration))

#### OpenID Connect Authentication
- **Type**: `oidc`
- **Description**: Single sign-on using OpenID Connect OAuth2 providers
- **Use Case**: Integration with identity providers like KeyCloak, Authentik, OneLogin, etc.
- **Configuration**: Requires OpenID Connect OAuth2 provider configuration (see [OpenID Connect OAuth2 auth section](#openid-connect-oauth2-configuration))

Note: OpenID Connect providers that don't implement discovery or host the discovery document at a non-spec complaint path (such as requiring a URL parameter) are not yet supported.

### OpenID Connect OAuth2 Configuration

If `auth.method` is set to `oidc`, then the Create Account function is disabled and authentication is done using the configured OpenID Connect provider.

| Option                    | Environment Variable    | Description                         | Default Value |
|---------------------------|-------------------------|-------------------------------------|---------------|
| `auth.oidc.provider_name` | AUTH_OIDC_PROVIDER_NAME | OpenID Connect OAuth2 Provider Name |               |
| `auth.oidc.provider_url`  | AUTH_OIDC_PROVIDER_URL  | OpenID Connect OAuth2 Provider URL  |               |
| `auth.oidc.client_id`     | AUTH_OIDC_CLIENT_ID     | OpenID Connect OAuth2 Client ID     |               |
| `auth.oidc.client_secret` | AUTH_OIDC_CLIENT_SECRET | OpenID Connect OAuth2 Client Secret |               |
| `auth.oidc.requested_scopes` | AUTH_OIDC_REQUESTED_SCOPES | OpenID Connect OAuth2 Requested Scopes | openid profile email |
| `auth.oidc.requested_id_token_claims` | AUTH_OIDC_REQUESTED_ID_TOKEN_CLAIMS | OpenID Connect OAuth2 Requested claims to put into the ID token |   |
| `auth.oidc.require_verified_email` | AUTH_OIDC_REQUIRE_VERIFIED_EMAIL | Only link an OIDC login to an existing account when the provider reports `email_verified` | false |

The OIDC redirect URI is constructed as `/oauth/<auth.oidc.provider_name>/callback` which will be added to the end of your normal hosting URL.

An OIDC login without a linked identity is attached to the existing account with the same email address. By default
this happens even if the provider has not verified that address, so anyone who can set an arbitrary email there could
take over that account. Set `auth.oidc.require_verified_email` to `true` (recommended) to refuse such logins. Leave it
off if your provider does not send the `email_verified` claim, and make sure users cannot set their own email there.

### LDAP Configuration

If `auth.method` is set to `ldap`, then the Create Account function is disabled and authentication is done using LDAP.
If the LDAP server authenticates a new user successfully, the Thunderdome user profile is automatically generated.

The following configuration options are specific to the LDAP authentication method:

| Option                | Environment Variable | Description                                                                    |
|-----------------------|----------------------|--------------------------------------------------------------------------------|
| `auth.ldap.url`       | AUTH_LDAP_URL        | URL to LDAP server, typically `ldap://host:port`                               |
| `auth.ldap.use_tls`   | AUTH_LDAP_USE_TLS    | Create a TLS connection after establishing the initial connection.             |
| `auth.ldap.bindname`  | AUTH_LDAP_BINDNAME   | Bind name / bind DN for connecting to LDAP. Leave empty for no authentication. |
| `auth.ldap.bindpass`  | AUTH_LDAP_BINDPASS   | Password for the bind.                                                         |
| `auth.ldap.basedn`    | AUTH_LDAP_BASEDN     | Base DN for the search for the user.                                           |
| `auth.ldap.filter`    | AUTH_LDAP_FILTER     | Filter for searching for the user's login id. See below.                       |
| `auth.ldap.mail_attr` | AUTH_LDAP_MAIL_ATTR  | The LDAP property containing the user's emil address.                          |
| `auth.ldap.cn_attr`   | AUTH_LDAP_CN_ATTR    | The LDAP property containing the user's name.                                  |

The default `filter` is `(&(objectClass=posixAccount)(mail=%s))`. The filter must include a `%s` that will be replaced
by the user's login id. The `mail_attr` configuration option must point to the LDAP attribute containing the user's
email address. The default is `mail`. The `cn_attr` configuration option must point to the LDAP attribute containing the
user's full name. The default is `cn`.

On Linux, the parameters may be tested on the command line:

```
ldapsearch -H auth.ldap.url [-Z] -x [-D auth.ldap.bindname -W] -b auth.ldap.basedn 'auth.ldap.filter' dn auth.ldap.mail auth.ldap.cn
```

The `-Z` is only used if `auth.ldap.use_tls` is set, the `-D` and `-W` parameter is only used if `auth.ldap.bindname` is
set.

### Header auth Configuration

If `auth.method` is set to `header`, then the Create Account function is disabled and authentication is done using
headers.
The assumption being that the only access to thunderdome is via a reverseproxy

The following configuration options are specific to the LDAP authentication method:

| Option                       | Environment Variable        | Default        | Description                               |
|------------------------------|-----------------------------|----------------|-------------------------------------------|
| `auth.header.usernameHeader` | AUTH_HEADER_USERNAME_HEADER | `Remote-User`  | The header to use for the user's username |
| `auth.header.emailHeader`    | AUTH_HEADER_EMAIL_HEADER    | `Remote-Email` | The header to use for the user's email    |

### Google OAuth

Thunderdome has support for Google OAuth authentication when the `auth.method` is set to `normal` and not `header`
or `ldap`, unless [magic link login](#email-magic-link-login) is required. Google Auth accounts are separate of internal users/password accounts even if they have the same email.

| Option                      | Environment Variable      | Description                | Default Value |
|-----------------------------|---------------------------|----------------------------|---------------|
| `auth.google.enabled`       | AUTH_GOOGLE_ENABLED       | Google OAuth Enabled       | false         |
| `auth.google.client_id`     | AUTH_GOOGLE_CLIENT_ID     | Google OAuth Client ID     |               |
| `auth.google.client_secret` | AUTH_GOOGLE_CLIENT_SECRET | Google OAuth Client Secret |               |

### Email Magic Link Login

When `auth.method` is set to `normal`, users can log in with a link sent to their account email. It's enabled by default
and requires a working [SMTP server](#smtp-mail-server-configuration). With `smtp.enabled` set to `false` the option is
hidden.

With `auth.method` set to `normal`, the server refuses to start if `auth.magic_link.required` is `true` while
`auth.magic_link.enabled` or `smtp.enabled` is `false`.

| Option                     | Environment Variable     | Description                                                   | Default Value |
|----------------------------|--------------------------|---------------------------------------------------------------|---------------|
| `auth.magic_link.enabled`  | AUTH_MAGIC_LINK_ENABLED  | Offer login by emailed link alongside email and password      | true          |
| `auth.magic_link.required` | AUTH_MAGIC_LINK_REQUIRED | Replace password login with the emailed link (needs enabled)  | false         |

```yaml
auth:
  method: normal
  magic_link:
    enabled: true # set to false to only allow password login
    required: false
```

- A link works once and expires after 15 minutes. One email is sent per address every 3 minutes.
- The login form responds the same whether or not an account exists. An address without an email and password account
  is sent a notice, with a registration link when `config.allow_registration` is enabled.
- Users with 2FA enabled are still asked for their authenticator code.
- Logging in by link marks the account email as verified.
- When required, the password login, forgot password, reset password and update password API endpoints are disabled.
- When required, registration and admin user creation don't ask for a password.
- When required, registering doesn't log the user in. The account is activated and logged in by the link emailed to it,
  which expires after 15 minutes. Another can be requested from the login page.
- When required, Google OAuth is disabled and a warning is logged if `auth.google.enabled` is also set. Users who signed
  in with Google use a link sent to their verified Google email to reach the same account, and registration is refused
  for that email. If an email and password account has the same address, the link logs in to that one instead.
- Turning `required` off again lets accounts created without a password set one through Forgot Password.

### Require Verified Email

With `auth.method` set to `normal`, password and passkey users can be made to verify their email address before they
can sign in. It's off by default. It needs a working [SMTP server](#smtp-mail-server-configuration), and the server
refuses to start if `auth.email_verification.required` is `true` while `smtp.enabled` is `false` or `auth.method` is not
`normal`.

| Option                              | Environment Variable                | Description                                       | Default Value |
|-------------------------------------|-------------------------------------|---------------------------------------------------|---------------|
| `auth.email_verification.required`  | AUTH_EMAIL_VERIFICATION_REQUIRED    | Refuse sign in until the account email is verified | false         |

```yaml
auth:
  method: normal
  email_verification:
    required: true
```

- Accounts that could sign in before it was turned on keep signing in unverified. They see a banner asking them to
  verify, with a button to send the email again. The cut off is stored in the database the first time the server starts
  with it on, and compared to when the account got its sign in credentials. Accounts made after that need to verify.
  Turning it off and on again keeps the original cut off: while it is off nobody is refused, and when it is back on
  accounts made after the cut off need to verify, including those registered while it was off.
- Registering doesn't log the user in. They are asked to check their email, and a guest who registers is logged out.
- A refused sign in explains why, and offers to send the verification email again. The request gets the same answer
  whether or not an account is waiting, is limited per address (one email every 3 minutes) and per client IP.
- Admins can mark an account's email as verified from the user's page in the admin area.
- LDAP, header and OpenID Connect users, and guests, aren't affected. Magic link login already verifies the email, and
  with `auth.magic_link.required` on this setting has no effect and a warning is logged.
- Completing Forgot Password marks the email as verified, as the link proves they own it.
- Every server instance behind a load balancer needs the same setting. One started without it doesn't refuse anyone
  itself, and doesn't change what the others do.

### Passkey Login

When `auth.method` is set to `normal`, users can log in with a passkey (WebAuthn), using their device's biometrics, PIN
or a security key instead of a password. It's enabled by default and needs no extra services. Users register passkeys
from their profile, and each passkey is stored separately from their password in the `auth_passkey` table.

Passkeys only work on the domain they were created for, and browsers only offer them over HTTPS (or on `localhost`).
A domain that can't hold passkeys, such as one starting with a dot or an IP address, turns passkeys off with a warning
in the log, set `auth.passkey.rp_id` and `auth.passkey.origins` to use them.
By default the domain is `http.domain` and the origin is `https://` and that domain, or with `http.secure_protocol`
set to `false` (local development) `http://` and the domain with and without `http.port`. Set `auth.passkey.origins`
when the app is reached some other way.

| Option                 | Environment Variable | Description                                                                          | Default Value |
|------------------------|----------------------|--------------------------------------------------------------------------------------|---------------|
| `auth.passkey.enabled` | AUTH_PASSKEY_ENABLED | Offer login with a passkey, and registering them                                     | true          |
| `auth.passkey.rp_id`   | AUTH_PASSKEY_RP_ID   | The domain passkeys are bound to, changing it stops registered passkeys from working | `http.domain` |
| `auth.passkey.rp_name` | AUTH_PASSKEY_RP_NAME | The name shown to users when they create a passkey                                   | Thunderdome   |
| `auth.passkey.origins` | AUTH_PASSKEY_ORIGINS | Addresses the app is served from, comma separated in the environment variable        | `http.domain` |

```yaml
auth:
  method: normal
  passkey:
    enabled: true # set to false to hide passkeys
    rp_id: ""
    rp_name: Thunderdome
    origins: [] # for example ["https://poker.example.com", "https://example.com"]
```

- A passkey must verify the user (biometrics or PIN), so logging in with one is already two factors and doesn't ask
  for an authenticator code, even when the user has 2FA enabled.
- Passkeys are an alternative to the password, magic link and Google login. They are turned off when
  `auth.magic_link.required` is on, as they would log in without the proof of the email address that mode asks for.
- The user is emailed when a passkey is added, with when it was added. A password reset (Forgot Password), or an admin
  setting the user's password from their admin user page, removes all their passkeys and ends their sessions, so
  recovering an account also removes any passkey a thief added. A user changing their own password from their
  profile keeps their passkeys, as the profile says, and can remove any they don't recognize there.
- Adding a passkey needs a signed in session and the user's password again, and their authenticator code when they
  have 2FA, so a stolen session alone can't add one. Wrong codes count towards the 2FA lockout, and attempts are
  limited to 5 per user every 15 minutes. Accounts with no password need 2FA to add a passkey. A user has one
  registration waiting at a time, for 5 minutes.
- Starting a passkey login stores nothing: its state is signed with `http.cookie_hashkey` into the token the browser
  sends back, which lasts 5 minutes. A login is only recorded once a passkey has signed it, so that it can't be used
  twice. No one can block passkey logins by starting many of them.
- Removing 2FA needs the user's password and a current authenticator code too, and emails them, as otherwise a stolen
  session could turn it off and then add a passkey with the password alone. An API key can't remove it.
- An admin can remove the 2FA of another user who lost their authenticator, which ends that user's sessions and emails
  them. Unlike removing your own, it needs neither their password nor a code, so verify who is asking first.
- Turning 2FA on needs the user's password too, so a stolen session or API key can't enroll an authenticator of its own
  and lock the owner out. An API key is refused. Accounts with no password must set one with Forgot Password first.
- Passkeys can only be added, listed and removed by a signed in user, an API key is refused as it would be a way to
  create a login.
- A user may register up to 20 passkeys and can remove them at any time. Removing a user removes their passkeys.
- A passkey whose signature counter goes backwards is refused, as it may have been copied, and its owner is emailed.
- Removing a passkey ends the user's other sessions, as the ones it created are not told apart. Admins can see a user's
  passkeys on their admin user page and remove them, which ends all of that user's sessions.
- Starting a passkey login is limited to 30 requests a minute for each client address, kept per instance, so with
  several instances the limit is that many times higher. The address is found as described for
  `http.trusted_proxies`, and IPv6 addresses are counted by their /64.
- Guests, users who only sign in with Google (they have no email and password account), and users who sign in with
  LDAP, header or OpenID Connect can't use passkeys.

### Organization SSO

With `auth.method` set to `normal`, organization admins can sign their members in through their own OpenID Connect
identity provider, such as Okta, Microsoft Entra ID, Google Workspace or Keycloak. Each organization sets up its own
provider from its settings page, and can have it provision members with
[SCIM](GUIDE.md#scim-provisioning). SAML and mapping identity provider claims to roles aren't supported.

It's off by default. Turn on `auth.org_sso.enabled`, and it works when all of these hold:

- `auth.method` is `normal`
- `config.organizations_enabled` is `true`
- `config.aes_hashkey` is set to your own value. Client secrets are encrypted with it, and the default key is public,
  so organization SSO stays off and a warning is logged while the default is in use.

On the hosted service it needs a subscribed organization. Self-hosted instances have every check without a subscription.

| Option                                   | Environment Variable                   | Description                                                                                                                                                       | Default Value |
|------------------------------------------|----------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------|
| `auth.org_sso.enabled`                   | AUTH_ORG_SSO_ENABLED                   | Whether organizations may set up SSO                                                                                                                              | false          |
| `auth.org_sso.allowed_private_networks`  | AUTH_ORG_SSO_ALLOWED_PRIVATE_NETWORKS  | Private address ranges (CIDR, or single addresses) that identity providers may be reached at, for one on your own network, comma separated in the environment variable | []            |

```yaml
auth:
  method: normal
  org_sso:
    enabled: true
    # an identity provider on your own network
    allowed_private_networks:
      - 10.20.0.0/16
```

- **Outbound calls.** The issuer URL is typed by an organization admin, so the server only calls identity providers over
  HTTPS, without a proxy, with short timeouts and a response size limit. Every address is checked when connecting,
  after DNS has answered, so a name that resolves to an internal address is refused. Loopback, private, link local and
  cloud metadata addresses are refused unless listed in `allowed_private_networks`. Link local addresses, where cloud
  metadata services answer, can't be allowed. Up to 3 redirects are followed, each to the same host over HTTPS.
- **Domains.** An organization claims email domains by adding a DNS TXT record. Only verified domains route people to
  its SSO or get accounts made for them. A domain can be verified by one organization at a time, and public mail
  domains such as gmail.com can't be claimed. Verified domains are checked again every day. One whose record is gone
  stops routing and making accounts at once, and is released after 30 days. A DNS outage doesn't count as a failure.
  An organization can verify up to 20 domains for its one identity provider. A domain covers exactly that domain, not
  its subdomains.
- **Accounts.** An identity is the organization and the provider's subject, and is never matched to an existing account
  by email. People signing in for the first time get an account, with the lowest organization role, only when their
  email is in a verified domain and no other account has it. People who already have an account link it from their
  profile while signed in. The provider's email must be the account's, or, for a renamed domain, an address in
  another of the organization's verified domains when the account's is in one too and no other account uses it. Only
  linking allows that, signing in never does, and only once the link Thunderdome emails to the account's own address
  is opened in the same browser. The password isn't enough, as anyone holding it could link their own identity of
  the organization; the email names the identity and tells the owner to change their password if it wasn't them.
  When the provider doesn't say the email is verified, Thunderdome emails a link to that email that has to be opened
  in the same browser. Without [SMTP](#smtp-mail-server-configuration) those sign ins are refused. A removed
  member can still sign in to their own account through the organization's SSO, but isn't made a member again.
- **Changing identity provider.** The issuer URL and client can only change while SSO is off, and a new issuer needs a
  new client secret and a new test sign in. Each member's identity from the previous issuer moves to the new one the
  first time they sign in through it, when the new provider asserts their account's email, in a verified domain, and
  they open the link Thunderdome emails them in the same browser. The provider saying the email is verified isn't
  enough for a move. Without SMTP members can't move, so they'd need new accounts.
- **Requiring SSO.** An organization can require its SSO for its verified domains, after a successful test sign in by
  an admin. Password, magic link, passkey, Google and OpenID Connect sign ins, password resets and registration are then
  refused for those accounts, and their other sessions and API keys stop working. One organization admin with a
  password and two-factor authentication is kept as a break-glass account, and loses that the moment either is removed.
  The settings page shows how many accounts in the verified domains haven't linked yet.
- **Link passes.** A member who hasn't linked yet and signs in with the right password (and two-factor code, if they
  have one) gets no session. They get a single use pass, valid for 10 minutes, that only starts linking their account
  to the organization's SSO. Once the identity provider asserts an email that can link (see Accounts), they're signed
  in through SSO; for an email that isn't their account's, only after the link sent to the account's address is opened. A member whose identity is from the organization's previous identity provider gets one too.
- **Ending access.** Removing a member, deleting the configuration or a lapsed subscription ends the sessions and API
  keys that came through that organization's SSO. Turning SSO off ends those sessions, and the API keys too only when
  the admin chooses to revoke them.
- **Rate limits.** Sign in, callback, domain discovery, confirmation and link passes are limited to 30 requests a minute per client
  address. Saving, testing and verifying are limited to 20 every 15 minutes per admin.
- Changes, domain claims, sign ins and refused sign ins are recorded in the organization's SSO audit log.
- **Instance admin page.** Admins see every organization's SSO status at `/admin/organization-sso`, and why the feature
  is unavailable when it is. They can stop requiring SSO or turn it off for an organization (`POST
  /api/admin/organizations/{orgId}/sso/unenforce` and `/disable`), but never turn it on or change its identity
  provider. These need a signed-in session, not an API key, and are audited as `admin_action`.
- Register `https://<your domain><path prefix>/oauth/org/<organization id>/callback` with the identity provider. The
  settings page shows the exact URL.

### Two-factor authentication limits

Users with 2FA have 5 minutes to enter their authenticator code after the first login step. After 5 wrong codes they
are locked out and emailed about it. Lockouts last 15 minutes, then 1 hour, then 4 hours, then 24 hours for each one
after that. Wrong codes count until a correct code is entered, which also returns the next lockout to 15 minutes. These
limits are not configurable.

A password reset doesn't lift a lockout. An administrator with database access can, once satisfied the request is
genuine:

```sql
UPDATE thunderdome.user_mfa SET failed_attempts = 0, lockout_count = 0, locked_until = NULL
WHERE user_id = '<user id>';
```

## HTTP Configuration

Configuring http settings allows for fine-tuning your self-hosted instance of Thunderdome to fit your infrastructure.

| Option                           | Environment Variable           | Description                                                                                              | Default Value |
|----------------------------------|--------------------------------|----------------------------------------------------------------------------------------------------------|---------------|
| `http.port`                      | PORT                           | Which port to listen for HTTP connections.                                                               | 8080          |
| `http.path_prefix`               | PATH_PREFIX                    | Prefix added to all application urls for shared domain use, in format of `/{prefix}` e.g. `/thunderdome` |               |
| `http.secure_protocol`           | HTTP_SECURE_PROTOCOL           | Whether app is accessed through HTTPS, used in OAUTH2 redirects                                          | true          |
| `http.secure_cookie`             | COOKIE_SECURE                  | Use secure cookies or not.                                                                               | true          |
| `http.backend_cookie_name`       | BACKEND_COOKIE_NAME            | The name of the backend cookie utilized for actual auth/validation                                       | warriorId     |
| `http.frontend_cookie_name`      | FRONTEND_COOKIE_NAME           | The name of the cookie utilized by the UI (purely for convenience not auth)                              | warrior       |
| `http.auth_state_cookie_name`    | HTTP_AUTH_STATE_COOKIE_NAME    | The name of the cookie utilized by the by auth state validation                                          | authState     |
| `http.write_timeout`             | HTTP_WRITE_TIMEOUT             | HTTP response write timeout in seconds                                                                   | 5             |
| `http.read_timeout`              | HTTP_READ_TIMEOUT              | HTTP request read timeout in seconds                                                                     | 5             |
| `http.idle_timeout`              | HTTP_IDLE_TIMEOUT              | HTTP request idle timeout in seconds                                                                     | 30            |
| `http.read_header_timeout`       | HTTP_READ_HEADER_TIMEOUT       | HTTP read header timeout in seconds                                                                      | 2             |
| `http.websocket_write_wait_sec`  | HTTP_WEBSOCKET_WRITE_WAIT_SEC  | Time allowed to write a message to the peer for Websocket connections                                    | 10            |
| `http.websocket_pong_wait_sec`   | HTTP_WEBSOCKET_PONG_WAIT_SEC   | Time allowed to read the next pong message from the peer for Websocket connections                       | 60            |
| `http.websocket_ping_period_sec` | HTTP_WEBSOCKET_PING_PERIOD_SEC | Send pings to peer with this period for Websocket connections. Must be less than pongWait.               | 54            |
| `http.search_indexing`           | HTTP_SEARCH_INDEXING           | Let search engines index the public pages, which `/sitemap.xml` lists. When false, `/robots.txt` disallows everything, pages say `noindex` and `/sitemap.xml` is not served | true          |
| `http.gzip_assets`               | HTTP_GZIP_ASSETS               | Gzip the JavaScript, CSS, SVG and JSON files of the UI for browsers that accept it. Turn on when no proxy or CDN in front of the app compresses them | false         |
| `http.trusted_proxies`           | HTTP_TRUSTED_PROXIES           | Addresses or CIDR ranges of the proxies in front of the app, comma separated in the environment variable | loopback and private ranges |

`http.trusted_proxies` decides which `X-Forwarded-For` entries are believed when finding a client's address, which
per-address limits such as the passkey login limit count by. A request's `X-Forwarded-For` is only read when it comes
from a trusted proxy, and the client is the first address, reading from the right, that isn't a trusted proxy. Entries
further left were written by the client and are ignored.

- The default trusts `127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `::1/128` and `fc00::/7`, which
  suits a reverse proxy on the same host or private network, such as Caddy or a Docker network. A client reaching the
  app directly from the internet then can't set its own address.
- Behind a CDN or load balancer with public addresses, add its ranges, or every user behind it shares one limit.
- Clients on a private network that reach the app directly can set their own address with the default. Set the
  proxies' own addresses instead where that matters.
- Set it to `[]` in the config file to ignore `X-Forwarded-For` entirely (an empty environment variable counts as
  unset).

### Search engines and link previews

The server gives each public page its own title, description, canonical link and Open Graph tags: the home page, the
Planning Poker, retrospectives, story mapping and projects pages, the daily standup, teams and organizations pages,
pricing and self-hosting (where subscriptions are on) and open source pages. Pages of features that are turned off aren't listed. The
canonical and preview addresses are built from `http.domain`, `http.secure_protocol` and `http.path_prefix`, so set
them to the address people use.

Every other address, which is behind a sign in or holds a shared link, is served with `noindex, nofollow`, no canonical
link and a plain title, and its path is never repeated in the page. Where `search_indexing` is off, every page is served
with `noindex, nofollow`.

`/robots.txt` and `/sitemap.xml` are served below `http.path_prefix`. Crawlers only read `robots.txt` at the root of a domain, so on a shared domain also reference `https://<domain><prefix>/sitemap.xml` from the root `robots.txt`, or submit it to search engines directly.

## Logging

Thunderdome writes its log as JSON to standard error.

| Option      | Environment Variable | Description                                                        | Default Value |
|-------------|----------------------|--------------------------------------------------------------------|---------------|
| `log.level` | LOG_LEVEL            | The least severe level written: `debug`, `info`, `warn` or `error` | info          |

Requests canceled because the client went away are logged at `debug`.

## Open Telemetry Tracing

Thunderdome features [Open Telemetry](https://opentelemetry.io/) tracing to aid in monitoring application performance.

| Option               | Environment Variable | Description                                                           | Default Value  |
|----------------------|----------------------|-----------------------------------------------------------------------|----------------|
| `otel.enabled`       | OTEL_ENABLED         | Whether or not Open Telemetry tracing is enabled                      | false          |
| `otel.service_name`  | OTEL_SERVICE_NAME    | Service name of Thunderdome                                           | thunderdome    |
| `otel.collector_url` | OTEL_COLLECTOR_URL   | Open Telemetry supported tracing tool e.g. Uptrace, DataDog           | localhost:4317 |
| `otel.insecure_mode` | OTEL_INSECURE_MODE   | Disables client transport security for the exporter's gRPC connection | false          |

## File storage

Images, such as those uploaded into work items or copied from Jira, GitHub, GitLab, Forgejo, Linear or Trello, are kept in the database unless you say otherwise,
which needs nothing but PostgreSQL. A site with many images can keep them in a directory or in an S3 compatible bucket
instead, which keeps the database small and its backups quick.

| Option                          | Environment Variable           | Description                                                                                                                        | Default     |
|---------------------------------|--------------------------------|------------------------------------------------------------------------------------------------------------------------------------|-------------|
| `storage.backend`               | STORAGE_BACKEND                | Where new images are kept: `database`, `filesystem` or `s3`                                                                      | database    |
| `storage.filesystem.path`       | STORAGE_FILESYSTEM_PATH        | The directory for `filesystem`, made when it isn't there                                                                           |             |
| `storage.s3.endpoint`           | STORAGE_S3_ENDPOINT            | The address of the service, such as `https://minio.example.com`. For Amazon S3 it is made from the region when left empty          |             |
| `storage.s3.region`             | STORAGE_S3_REGION              | The region the requests are signed for. Services other than Amazon S3 usually accept the default                                   | us-east-1   |
| `storage.s3.bucket`             | STORAGE_S3_BUCKET              | The bucket, which has to exist already                                                                                             |             |
| `storage.s3.access_key`         | STORAGE_S3_ACCESS_KEY          | The access key                                                                                                                     |             |
| `storage.s3.secret_key`         | STORAGE_S3_SECRET_KEY          | The secret key. Keep it out of files that are committed                                                                            |             |
| `storage.s3.session_token`      | STORAGE_S3_SESSION_TOKEN       | The session token that goes with temporary credentials                                                                             |             |
| `storage.s3.path_style`         | STORAGE_S3_PATH_STYLE          | Put the bucket in the path of the address, rather than in the name of the host. MinIO and many others need it                      | false       |
| `storage.s3.prefix`             | STORAGE_S3_PREFIX              | A folder to keep everything in, to share a bucket with something else. Use a different one for each site that shares a bucket      |             |

```yaml
storage:
  backend: s3
  s3:
    endpoint: https://minio.example.com
    bucket: thunderdome
    path_style: true
    prefix: production
    access_key: ...
    secret_key: ...
```

- **The setting is checked when the app starts.** It keeps a small file in each place that is set up, reads it and
  removes it, and refuses to start when that fails, so a wrong key or a missing bucket shows at once rather than when
  the first image is uploaded.
- **Only new images go where `storage.backend` says.** Images already kept elsewhere stay where they are and are still
  read from there, as long as that place is set up, so changing the setting breaks nothing. A place that is set up is
  read from even when it isn't the one chosen, so keep a bucket's settings after moving to a directory for as long as
  images are in it. To move the images that are already kept, see [moving images](#moving-images).
- **Everyone who may open an image still goes through the app.** Images are not given a public address: the app checks
  that the person can open the project or game and then sends the image, so the bucket and directory can stay private.
- **A directory has to be shared** by every instance of the app that uses the same database, and kept in backups with it.
  In a container, make it a volume.
- **A bucket needs permission to** put, get, delete and list objects. Requests are signed with Signature Version 4, and the
  endpoint can be any service that speaks the S3 API, such as Amazon S3, MinIO, Cloudflare R2, Backblaze B2 or Ceph.
- **Files are cleaned up in the background.** Deleting a project, a game or an image removes its row, and within about an hour
  a sweep removes the file. The sweep only removes files the app made, that nothing in the database points to and
  that are over an hour old, and one instance does it at a time. It refuses to remove anything when more than half of
  what it found has no row, which means the files belong to another site, as when two sites share a bucket without
  different prefixes.
- **Back up the database and the files together.** An image whose file is missing is shown as not found.

To try a bucket locally, `docker-compose.s3.yml` adds [RustFS](https://rustfs.com), an S3 compatible server, and makes the
bucket for the app. It is for development only, as it uses fixed credentials:

```bash
docker compose -f docker-compose.yml -f docker-compose.s3.yml up --build
```

### Moving images

`migrate-images` moves images that are kept in the database, or in another place, to where new images go. Use it after
turning on a directory or a bucket, or to change from one to the other.

```sh
thunderdome migrate-images --dry-run                      # how many images and bytes would be moved
thunderdome migrate-images                                # all that aren't where storage.backend says
thunderdome migrate-images --to s3 --from database        # only those in the database, to the bucket
thunderdome migrate-images --to filesystem --from s3       # from the bucket to the directory
thunderdome migrate-images --limit 1000                   # a thousand at a time
```

- It reads the same settings as the app, so give it the same configuration file or environment. A place images are
  moved from has to be set up as well as the one they go to.
- Each image is moved on its own: its bytes are kept in the new place, the image is pointed to them only if it hasn't
  changed meanwhile, and then what was kept before is removed. Stopping it with Ctrl-C, or running it again, loses
  nothing, and it **can be run while the app is running**. One that can't be moved, such as one whose file is missing,
  is left where it is and counted, and the command exits with an error at the end.
- Images are moved to `filesystem` or `s3`, not back into the database.
- The database doesn't give back the space of images that were moved out of it until it is vacuumed. `VACUUM` lets it
  be used again, and `VACUUM FULL` makes the files smaller, which locks the tables while it runs.
- The database has to be up to date. Start the app, or run `migrate up`, before the first run after an upgrade.

### Attachments

Files can be attached to work items and test cases, such as screenshots, documents and logs, **only while `feature.project_attachments`
is `true` (it is `false` by default) and `storage.backend` is `filesystem` or `s3`**. They are never kept in the database, so with the default `database` the option isn't shown and
the upload route isn't there. Turn on a directory or a bucket first, as described above.

The same settings allow files in [wiki pages](GUIDE.md#wiki-files) where `feature.wiki` is on: with the same types and
largest file, and with a subscription of the wiki's owner where subscriptions are enabled.
`config.project_attachments_max_mb` covers a project's wiki, work items, risks and test cases together, and is also the most each
organization's, department's or team's wiki may hold.

| Option                              | Environment Variable              | Description                                                                        | Default |
|-------------------------------------|-----------------------------------|------------------------------------------------------------------------------------|---------|
| `config.attachment_max_mb`          | CONFIG_ATTACHMENT_MAX_MB          | The largest file that can be attached, from 1 to 100 MB                            | 10      |
| `config.project_attachments_max_mb` | CONFIG_PROJECT_ATTACHMENTS_MAX_MB | The most all the attachments of a project, or of another wiki, may take up, at least the size of a file | 500     |

- **With `config.subscriptions_enabled`, attaching needs a subscription** of the team or organization that owns the
  project. Without one, files already attached can still be listed, downloaded and removed. Without subscriptions
  enabled, every project may attach files.
- **Only these types are accepted:** `png`, `jpg`, `jpeg`, `gif`, `webp`, `txt`, `md`, `json`, `pdf`, `doc` and `docx`.
  The file has to be what its name says, so a renamed file is refused. SVG, HTML and video are not accepted.
- **Files are not scanned for viruses.** `doc` and `docx` files can carry macros. If you need a scan, do it in front of
  the bucket or the directory.
- **Files are always downloaded, never shown in a page.** They are sent with a fixed type, `nosniff` and a policy
  that blocks scripts, whatever they hold. Only people who can open the project can download them, through the app.
- **Only who attached a file, or a project admin, can remove it.** Adding and removing show in the item's history.
  Removing an item or a project removes its files in the background, about an hour later, as for images.
- **Files already attached stay available** to the API, and can be removed, if files go back into the database and
  the place they are kept is still set up. Nothing new can be attached and the page doesn't show them.
- **`migrate-images` moves them too,** between a directory and a bucket.
- **A Jira project import can copy the files of its issues** into attachments, when the person importing ticks it. The
  server downloads them with that person's Jira connection, so they count against the same limits.
- Back up the files with the database, as for images. A file that is missing can't be downloaded.

#### Storyboard attachments

Files can also be attached to storyboard stories, with the same types, checks and limits, **only while
`feature.storyboard_attachments` is `true` (it is `false` by default) and `storage.backend` is `filesystem` or `s3`**.
It doesn't need `feature.project`.

- **`config.attachment_max_mb` is the largest file, and `config.project_attachments_max_mb` the most all the files of
  one storyboard may take up together**, so a storyboard has the same room as a project.
- **With `config.subscriptions_enabled`, attaching needs a subscription:** of the person attaching, of the owner of the
  storyboard, or of the team the storyboard belongs to (an organization's subscription covers its teams). Without one,
  files already attached can still be listed, downloaded and removed. Without subscriptions enabled, every storyboard
  may attach files.
- **Only who attached a file, or a facilitator of the storyboard, can remove it.** Removing a story or a storyboard
  removes its files in the background, about an hour later.
- **`migrate-images` moves them too,** between a directory and a bucket.

#### Risk attachments

Files can also be attached to risks, with the same types, checks and limits, **only while `feature.risk_attachments`
is `true` (it is `false` by default), `feature.risks` is on and `storage.backend` is `filesystem` or `s3`**. It doesn't
need `feature.project`.

- **`config.attachment_max_mb` is the largest file, and `config.project_attachments_max_mb` the most** the files of the
  risks of one organization, department or team may take up together. A Project's risk files share its room with those
  of its work items and wiki.
- **With `config.subscriptions_enabled`, attaching needs a subscription** of the organization, team or Project that the
  risk is registered with. Without one, files already attached can still be downloaded and removed.
- **Those who can view a risk can open its files.** Deleting a risk removes its files in the background, about an hour
  later.
- **`migrate-images` moves them too,** between a directory and a bucket.

## Running more than one instance

Games, retrospectives, storyboards, check-ins and the live views of projects and wikis keep their open rooms in the memory of
the instance that people connected to, so by default there can be only one instance. A websocket bus lets several share
their rooms: what happens in a room on one instance reaches the people connected to the others. It is free, and the
`postgres` driver needs nothing beyond the database the app already uses. See
[Running more than one instance](INSTALLATION.md#running-more-than-one-instance) for choosing a driver.

| Option                          | Environment Variable           | Description                                                                                                         | Default |
|---------------------------------|--------------------------------|---------------------------------------------------------------------------------------------------------------------|---------|
| `ws.bus.driver`                 | WS_BUS_DRIVER                  | `memory`, `postgres`, `nats` or `redis` (Valkey too). `memory` keeps rooms in the instance, for one instance only    | memory  |
| `ws.bus.postgres.dsn`           | WS_BUS_POSTGRES_DSN            | How the listening connection reaches PostgreSQL, when that can't be as the app does. See the pooling note below        |         |
| `ws.bus.nats.urls`              | WS_BUS_NATS_URLS               | The servers, separated by commas, such as `nats://nats-1:4222,nats://nats-2:4222`                                     |         |
| `ws.bus.nats.prefix`            | WS_BUS_NATS_PREFIX             | What every subject starts with, to share a server with something else                                                | thunderdome.ws |
| `ws.bus.nats.name`              | WS_BUS_NATS_NAME               | The name of the connection in the server's monitoring                                                                 | thunderdome |
| `ws.bus.nats.token`             | WS_BUS_NATS_TOKEN              | Signs in with a token. Use one of token, user and password, creds file and NKey seed file                             |         |
| `ws.bus.nats.user`, `.password` | WS_BUS_NATS_USER, WS_BUS_NATS_PASSWORD | Signs in with a user and password                                                                            |         |
| `ws.bus.nats.creds_file`        | WS_BUS_NATS_CREDS_FILE         | A NATS credentials file, which holds a JWT and a seed                                                                 |         |
| `ws.bus.nats.nkey_seed_file`    | WS_BUS_NATS_NKEY_SEED_FILE     | A file holding an NKey seed                                                                                           |         |
| `ws.bus.nats.tls`               | WS_BUS_NATS_TLS                | Connect with TLS, which setting a CA or certificate does too                                                          | false   |
| `ws.bus.nats.ca_file`           | WS_BUS_NATS_CA_FILE            | The CA that signed the server's certificate                                                                           |         |
| `ws.bus.nats.cert_file`, `.key_file` | WS_BUS_NATS_CERT_FILE, WS_BUS_NATS_KEY_FILE | The certificate and key that identify this instance                                                     |         |
| `ws.bus.redis.url`              | WS_BUS_REDIS_URL               | One server, `redis://[user:password@]host:port/db`, or `rediss://` for TLS. Use one of url, Sentinel and cluster      |         |
| `ws.bus.redis.sentinel_master_name` | WS_BUS_REDIS_SENTINEL_MASTER_NAME | The master to find through Sentinel                                                                      |         |
| `ws.bus.redis.sentinel_addrs`   | WS_BUS_REDIS_SENTINEL_ADDRS    | The Sentinels, `host:port`, separated by commas in the environment                                                    |         |
| `ws.bus.redis.sentinel_password` | WS_BUS_REDIS_SENTINEL_PASSWORD | The password of the Sentinels, when they have one of their own                                                       |         |
| `ws.bus.redis.cluster_addrs`    | WS_BUS_REDIS_CLUSTER_ADDRS     | The nodes of a Redis Cluster, `host:port`. It uses sharded Pub/Sub, which needs Redis 7 or Valkey 7.2                 |         |
| `ws.bus.redis.prefix`           | WS_BUS_REDIS_PREFIX            | What every channel starts with, to share a server with something else                                                | thunderdome:ws |
| `ws.bus.redis.username`, `.password`, `.db` | WS_BUS_REDIS_USERNAME, WS_BUS_REDIS_PASSWORD, WS_BUS_REDIS_DB | For Sentinel and Cluster. A URL carries its own. A cluster has no `db` | |
| `ws.bus.redis.tls`, `.ca_file`, `.cert_file`, `.key_file` | WS_BUS_REDIS_TLS, WS_BUS_REDIS_CA_FILE, WS_BUS_REDIS_CERT_FILE, WS_BUS_REDIS_KEY_FILE | TLS for Sentinel and Cluster, as for NATS | |

```yaml
ws:
  bus:
    driver: nats
    nats:
      urls: nats://nats:4222
      creds_file: /etc/thunderdome/nats.creds
```

- **The bus is checked when the app starts.** An unknown driver, a missing server address, or a server that can't be
  reached stops the app with the reason, so a mistake shows at once.
- **Every instance needs the same driver and settings,** the same database, and the same `ws.bus.*.prefix` where one is
  set. Instances that don't share a bus can't see each other's rooms.
- **`/readyz` reports the bus.** It answers 200 while the bus can be reached and 503 while it can't, and counts
  `publishErrors`, `reconnects` and `droppedConnections` since the instance started. Use it as a readiness check and keep
  `/healthz` for liveness: a down bus is not fixed by restarting the instance. The bus's errors and reconnects are in the
  log too.
- **Delivery is at most once.** What is sent while an instance's connection to the bus is down is not delivered to it.
  The instance connects again by itself and asks the others who is in its rooms, and people's own reloads cover the rest.
  The bus is for what is happening now and does not keep history.
- **Claims are kept in PostgreSQL** whichever driver is used, in a table that is not logged to disk, so that two people
  on different instances can't change one thing at once. Only the `memory` driver keeps them in the instance.
- **Starting an instance doesn't disturb the others.** A single instance marks everyone inactive in games when it
  starts, to clear what a crash left. Instances sharing a bus first look in PostgreSQL for others that said they were
  running in the last 30 seconds, and only do that when there are none. A cluster that went down together is cleared by
  the first instance up once its last beats have lapsed.
- **Wiki pages written together are kept in PostgreSQL** too, in tables that are not logged to disk. The changes of a
  page are one list for every instance, so someone joining on any instance gets the document everyone else is writing,
  and what is typed on one reaches the writers on the others through the bus. They are forgotten once nobody is writing
  the page, and an instance that stops without leaving frees its writers after a minute.
- **PgBouncer.** The `postgres` driver holds one connection open to listen, which can't go through PgBouncer in
  transaction pooling mode. Set `ws.bus.postgres.dsn` to reach PostgreSQL directly for that connection, or use another
  driver. Everything else the bus does uses the app's normal connections.
- **Payloads.** PostgreSQL limits a notification to about 8 KB. Larger events are kept in a table for a minute and
  announced by a pointer, which instances read once and the bus then deletes. NATS refuses an event larger than the
  server's `max_payload`, 1 MB unless you raise it.
- **Secrets.** Keep passwords, tokens and keys out of files that are committed, as for the other settings.

To try two instances on one machine, `docker-compose.cluster.yml` adds a second instance on port 8081, and
`docker-compose.nats.yml` and `docker-compose.redis.yml` add a server. They are for development only, as they have no
passwords.

## Optional configuration items

The following configuration items have sane defaults however aid in fine tuning your self-hosted instance to fit your
needs.

| Option                                  | Environment Variable                  | Description                                                                                                                              | Default Value                                             |
|-----------------------------------------|---------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------|
| `config.allowedPointValues`             | CONFIG_POINTS_ALLOWED                 | List of available point values for creating games.                                                                                       | 0, 1/2, 1, 2, 3, 5, 8, 13, 20, 21, 34, 40, 55, 100, ?, ☕️ |
| `config.defaultPointValues`             | CONFIG_POINTS_DEFAULT                 | List of default selected points for new games.                                                                                           | 1, 2, 3, 5, 8 , 13, ?                                     |
| `config.default_point_average_rounding` | CONFIG_DEFAULT_POINT_AVERAGE_ROUNDING | Default selected rounding method used in calculating the average of voted points (when numeric).  Can only be one of ceil, floor, round. | ceil                                                      |
| `config.show_warrior_rank`              | CONFIG_SHOW_RANK                      | Set to enable an icon showing the rank of a user during game.                                                                            | false                                                     |
| `config.avatar_service`                 | CONFIG_AVATAR_SERVICE                 | Avatar service used, possible values see next paragraph                                                                                  | gravatar                                                  |
| `config.toast_timeout`                  | CONFIG_TOAST_TIMEOUT                  | Number of milliseconds before notifications are hidden.                                                                                  | 1000                                                      |
| `config.allow_guests`                   | CONFIG_ALLOW_GUESTS                   | Whether or not to allow guest (anonymous) users.                                                                                         | true                                                      |
| `config.allow_registration`             | CONFIG_ALLOW_REGISTRATION             | Whether or not to allow user registration (outside Admin).                                                                               | true                                                      |
| `config.allow_jira_import`              | CONFIG_ALLOW_JIRA_IMPORT              | Whether or not to allow import plans from JIRA XML, and issues into a project from a JIRA XML export.                                                                                      | true                                                      |
| `config.allow_csv_import`               | CONFIG_ALLOW_CSV_IMPORT               | Whether or not to allow import plans from a csv file, and issues into a project from a csv file                                                                                     | true                                                      |
| `config.default_locale`                 | CONFIG_DEFAULT_LOCALE                 | The default locale (language) for the UI                                                                                                 | en                                                        |
| `config.integrations_block_private_addresses` | CONFIG_INTEGRATIONS_BLOCK_PRIVATE_ADDRESSES | Whether to refuse connecting to Jira, Confluence, GitLab, Forgejo and GitHub Enterprise Server instances on private, loopback and link local addresses. Turn on where users should not reach your internal network. Leave it off for a Confluence, GitLab, Forgejo or GitHub Enterprise Server on your own network. HTTP proxy settings are not used for these calls when on. | false |
| `config.attachment_max_mb` | CONFIG_ATTACHMENT_MAX_MB | The largest file that can be attached to a work item, from 1 to 100. Needs `storage.backend` to be `filesystem` or `s3`, see [Attachments](#attachments) | 10 |
| `config.project_attachments_max_mb` | CONFIG_PROJECT_ATTACHMENTS_MAX_MB | The most a project's attachments may take up together | 500 |
| `config.feedback_post_limit` | CONFIG_FEEDBACK_POST_LIMIT | How many ideas one address may post to feedback portals in an hour. Past it, posting is refused until the hour is over | 5 |
| `config.feedback_vote_limit` | CONFIG_FEEDBACK_VOTE_LIMIT | How many votes, or votes taken back, one address may make on feedback portals in a minute. Each voter is held to the same limit | 30 |
| `config.feedback_honeypot` | CONFIG_FEEDBACK_HONEYPOT | Drop posts and votes that fill in the field people never see, answering as if they were taken. Cannot affect a person | true |
| `config.feedback_form_token` | CONFIG_FEEDBACK_FORM_TOKEN | Ask posts and votes for the signed token the portal gives when it loads (`formToken` of `GET /api/shared/feedback/{slug}`), signed with `config.aes_hashkey` and not stored. Programs using the API fetch the portal first | true |
| `config.feedback_min_seconds` | CONFIG_FEEDBACK_MIN_SECONDS | How many seconds after the portal loaded a post may be sent. Needs `config.feedback_form_token` | 3 |
| `config.feedback_token_max_hours` | CONFIG_FEEDBACK_TOKEN_MAX_HOURS | How many hours a form token is good for. The portal gets a new one on every load | 24 |
| `config.feedback_max_links` | CONFIG_FEEDBACK_MAX_LINKS | The most links (`http://`, `https://`, `www.`) a post may have, 0 for any number | 0 |
| `config.feedback_blocked_terms` | CONFIG_FEEDBACK_BLOCKED_TERMS | Comma separated texts, in any case, that a post may not have | |
| `config.feedback_content_action` | CONFIG_FEEDBACK_CONTENT_ACTION | What happens to a post with too many links or a blocked term: `reject` it, or `hold` it for a moderator, even on a portal that doesn't moderate. Held posts count toward the 200 that may wait | reject |
| `config.feedback_duplicate_window_minutes` | CONFIG_FEEDBACK_DUPLICATE_WINDOW_MINUTES | Minutes in which one address may not post the same text again, 0 for no check. Kept in memory of each instance | 0 |
| `config.feedback_require_login` | CONFIG_FEEDBACK_REQUIRE_LOGIN | Make every feedback portal need a signed in account to post and vote. Anyone may still read a portal. Portal admins then see their own setting as on and locked. See [Feedback portal](GUIDE.md#feedback-portal) | false |
| `config.invite_resend_max_attempts` | CONFIG_INVITE_RESEND_MAX_ATTEMPTS | How many times emailing a queued invite again is tried before giving up, from 1 to 20. An invite is queued when its email fails to send, see [Notifications and Invites](GUIDE.md#notifications-and-invites) | 5 |
| `config.invite_resend_retry_minutes` | CONFIG_INVITE_RESEND_RETRY_MINUTES | How many minutes a failed try waits, multiplied by the tries made so far, before the next, from 1 to 1440 | 15 |
| `config.invite_resend_batch_size` | CONFIG_INVITE_RESEND_BATCH_SIZE | How many queued invites are emailed each minute, from 1 to 500. Lower it if your mail server limits how fast you can send | 10 |
| `config.item_email_notifications` | CONFIG_ITEM_EMAIL_NOTIFICATIONS | Whether to email work item notifications (assigned, mentioned, replies and changes to watched items) roadmap status updates, certification expiry reminders and review reminders to people who have not turned them off on their profile. Needs `smtp.enabled`. Only registered users with a verified email are emailed, and only about notifications from the last 24 hours | true |
| `config.allow_external_api`             | CONFIG_ALLOW_EXTERNAL_API             | Whether or not to allow External API access                                                                                              | true                                                      |
| `config.external_api_verify_required`   | CONFIG_EXTERNAL_API_VERIFY_REQUIRED   | Whether External API access requires user to be email verified, both to create an API key and each time one is used                     | true                                                      |
| `config.user_apikey_limit`              | CONFIG_USER_APIKEY_LIMIT              | Limit users number of API keys                                                                                                           | 5                                                         |
| `config.show_active_countries`          | CONFIG_SHOW_ACTIVE_COUNTRIES          | Whether or not to show active countries on landing page                                                                                  | false                                                     |
| `config.cleanup_battles_days_old`       | CONFIG_CLEANUP_BATTLES_DAYS_OLD       | How many days back to clean up old games, e.g. games older than 180 days. Triggered manually by Admins .                                 | 180                                                       |
| `config.cleanup_retros_days_old`        | CONFIG_CLEANUP_RETROS_DAYS_OLD        | How many days back to clean up old retros, e.g. retros older than 180 days. Triggered manually by Admins .                               | 180                                                       |
| `config.cleanup_storyboards_days_old`   | CONFIG_CLEANUP_STORYBOARDS_DAYS_OLD   | How many days back to clean up old storyboards, e.g. storyboards older than 180 days. Triggered manually by Admins .                     | 180                                                       |
| `config.cleanup_guests_days_old`        | CONFIG_CLEANUP_GUESTS_DAYS_OLD        | How many days back to clean up old guests, e.g. guests older than 180 days. Triggered manually by Admins.                                | 180                                                       |
| `config.organizations_enabled`          | CONFIG_ORGANIZATIONS_ENABLED          | Whether or not creating organizations (with departments) are enabled                                                                     | true                                                      |
| `config.require_teams`                  | CONFIG_REQUIRE_TEAMS                  | Whether or not creating games, retrospectives, and storyboards require being associated to a Team                                                | false                                                     |
| `config.storyboard_history_days`        | CONFIG_STORYBOARD_HISTORY_DAYS        | How many days the activity log of a storyboard is kept. 0 or less turns the log off; snapshots and the archive are not affected. | 30                                                        |
| `feature.poker`                         | FEATURE_POKER                         | Enable or Disable Agile Story Pointing (Poker) feature                                                                                   | true                                                      |
| `feature.retro`                         | FEATURE_RETRO                         | Enable or Disable Agile Retrospectives feature                                                                                           | true                                                      |
| `feature.sprint_review`                 | FEATURE_SPRINT_REVIEW                 | Enable or Disable live Sprint Reviews                                                                                                    | true                                                      |
| `feature.storyboard`                    | FEATURE_STORYBOARD                    | Enable or Disable Agile Storyboard feature                                                                                               | true                                                      |
| `feature.project`                       | FEATURE_PROJECT                       | Enable or Disable the Projects feature                                                                                                   | true                                                      |
| `feature.health_check`                  | FEATURE_HEALTH_CHECK                  | Enable or Disable Team Health Checks feature                                                                                             | true                                                      |
| `feature.story_image_import`            | FEATURE_STORY_IMAGE_IMPORT            | Allow the images of Jira, GitHub, GitLab, Forgejo and Linear descriptions to be copied into Planning Poker stories when imported, when the person importing chooses to. They are kept where [file storage](#file-storage) says, up to 50 MB for each game, and shown to everyone who can open the game | false |
| `feature.mcp`                           | FEATURE_MCP                           | Serve an [MCP](#mcp-server) endpoint at `/api/mcp` for AI agents, with tools for the features that are on. Needs `config.allow_external_api`. A paid feature when subscriptions are on | true |
| `feature.mcp_oauth` | FEATURE_MCP_OAUTH | Let apps [sign in to MCP with OAuth](#oauth-sign-in-for-mcp) rather than an API key. Needs `feature.mcp` | false |
| `feature.project_attachments`           | FEATURE_PROJECT_ATTACHMENTS           | Allow files to be attached to work items and test cases and added to wiki pages. For work items it needs `feature.project`. Needs a `filesystem` or `s3` [file storage](#file-storage), see [Attachments](#attachments) | false |
| `feature.storyboard_attachments`      | FEATURE_STORYBOARD_ATTACHMENTS      | Allow files to be attached to storyboard stories. Needs a `filesystem` or `s3` [file storage](#file-storage), and a subscription of the user, the storyboard's owner or its team when subscriptions are on, see [Storyboard attachments](#storyboard-attachments) | false |
| `feature.project_outbound_webhooks`     | FEATURE_PROJECT_OUTBOUND_WEBHOOKS     | Allow outbound webhooks: projects, which need `feature.project`, wikis and organizations tell addresses of what happens in them. A paid feature when subscriptions are on. See [Outbound webhooks](#outbound-webhooks) | true |
| `feature.diagram`                       | FEATURE_DIAGRAM                       | Give organizations, departments, teams and projects diagrams. A project's also needs `feature.project`        | true    |
| `feature.sketchboard`                   | FEATURE_SKETCHBOARD                   | Give organizations, departments, teams and projects sketchboards. A project's also needs `feature.project`      | true    |
| `feature.risks`                         | FEATURE_RISKS                         | Give organizations, departments, teams and projects risk registers. A project's also needs `feature.project` | true    |
| `feature.risk_attachments`              | FEATURE_RISK_ATTACHMENTS              | Allow files to be attached to risks. Needs `feature.risks`, a `filesystem` or `s3` [file storage](#file-storage), and a subscription of the risk's owner when subscriptions are on, see [Risk attachments](#risk-attachments) | false |
| `feature.wiki`                          | FEATURE_WIKI                          | Give organizations, departments, teams and projects a wiki. A project's also needs `feature.project` | true |
| `feature.storyboard_public_links`       | FEATURE_STORYBOARD_PUBLIC_LINKS       | Let facilitators give a storyboard a view only link that anyone who has it reads without signing in. Needs `feature.storyboard`. Turning it off stops every link | true |
| `feature.sketchboard_public_links`      | FEATURE_SKETCHBOARD_PUBLIC_LINKS      | Let admins give a sketchboard a view only link that anyone who has it reads without signing in. Needs `feature.sketchboard`. Turning it off stops every link | true |
| `feature.diagram_public_links`          | FEATURE_DIAGRAM_PUBLIC_LINKS          | Let admins give a diagram a view only link that anyone who has it reads without signing in. Needs `feature.diagram`. Turning it off stops every link | true |
| `feature.wiki_public_links`             | FEATURE_WIKI_PUBLIC_LINKS             | Let admins of a wiki give a page a link that anyone who has it reads without signing in. Needs `feature.wiki`. Turning it off stops every link | true |
| `feature.wiki_embeds`                   | FEATURE_WIKI_EMBEDS                   | Let wiki pages embed videos, designs and boards of the services below, see [Wiki embeds](#wiki-embeds). Needs `feature.wiki`. Turning it off shows every embed as a link and stops the app allowing any other origin to be framed | true |
| `feature.wiki_embed_services`           | FEATURE_WIKI_EMBED_SERVICES           | The services pages may embed, comma separated in the environment variable: `youtube`, `vimeo`, `loom`, `figma`, `miro`, `google`, `lucid`, `codepen`, `spotify`. Empty allows all of them | all |
| `feature.project_feedback_portal`       | FEATURE_PROJECT_FEEDBACK_PORTAL       | Let admins of a project give it a public portal where anyone posts ideas and votes, see [Feedback portal](GUIDE.md#feedback-portal). Needs `feature.project`. A paid feature when subscriptions are on. Turning it off closes every portal. Emails about status changes need `smtp.enabled` | true |
| `feature.project_image_uploads`         | FEATURE_PROJECT_IMAGE_UPLOADS         | Allow images to be uploaded into work item descriptions, wiki pages and diagrams. They are kept where [file storage](#file-storage) says. In work items it needs `feature.project`             | false                                                      |
| `feature.user_avatar_uploads`           | FEATURE_USER_AVATAR_UPLOADS           | Allow people to upload a picture to be their avatar, in place of Gravatar or the generated avatars. See [Uploaded avatars](#uploaded-avatars)                  | false                                                       |
| `feature.logo_uploads` | FEATURE_LOGO_UPLOADS | Allow logos to be uploaded for projects, teams, organizations and departments. See [Colors and logos](#colors-and-logos-for-projects-teams-organizations-and-departments) | false |

Only admins can list pending invites. With `ldap` or `header` authentication users can list and reject their own pending
invites without a verified account, as the directory or proxy already vouches for their email address.

### Wiki embeds

Pages can embed content of other services, see [Embeds](GUIDE.md#wiki). They are safe by default:

- **Only the allowlist.** A page keeps the link, and the server turns it into the address the service shows it from, so
  a page can't hold an arbitrary frame. Only `https` links of the service's own sites that name a video, file, board or
  document are embedded, anything else is a link.
- **The content security policy follows the setting.** `frame-src` allows the app and the origins of the services
  allowed, which are `www.youtube-nocookie.com`, `player.vimeo.com`, `www.loom.com`, `www.figma.com`, `miro.com`,
  `docs.google.com`, `lucid.app`, `codepen.io` and `open.spotify.com`, and never more. With `feature.wiki_embeds` off,
  or a service left out of `feature.wiki_embed_services`, its origin is not allowed. An unknown service name stops the
  app from starting.
- **A sandboxed frame.** Frames are lazy loaded, sandboxed and given no more of the page than the address. YouTube is
  loaded from its no-cookie domain and Vimeo is asked not to track, where the service allows it. Others may set their own
  cookies once a reader uses them.
- **Public links.** Where `feature.wiki_public_links` is on, a page's embeds are shown to those who read it by its link
  the same as to signed in readers, so a reader's browser loads the service. Leave out the services, or turn embeds off,
  to keep that from happening.
- A Markdown download or export holds the link in place of an embed.

### Outbound webhooks

With `feature.project_outbound_webhooks` on, project admins can have a project tell addresses of what happens in it, see
[Outbound webhooks](GUIDE.md#outbound-webhooks) in the guide. With `feature.wiki` on too, admins of a team, department or organization can have its wiki tell addresses of what happens in it. With `config.organizations_enabled` on, organization admins can have their organization tell addresses of changes to its people, see [Organization webhooks](GUIDE.md#organization-webhooks). When subscriptions are enabled, a project needs a
subscription to add webhooks, send tests or send deliveries again. Without one, what was queued waits, and is sent when
there is a subscription again or dropped after 30 days.

- Events are written in the same database transaction as the change that caused them, then sent by the server every ten
  seconds, up to eight at once. Turning the feature off stops sending, and what is waiting is kept for 30 days.
- Addresses are typed by project admins, so a webhook can be made to call a server on your internal network. **If
  people you don't fully trust can admin projects, such as on a public server, set
  `config.integrations_block_private_addresses` to `true`**. Private, loopback and link local addresses are then
  refused, as they are for Jira and the other integrations. It is off by default so that self hosted tools on your own
  network can be reached.
- Webhooks don't follow redirects and give up on an address that takes more than 10 seconds to answer.
- Signing secrets are encrypted with `config.aes_hashkey`, so changing it ends the sending to every webhook until its
  secret is replaced.
- Deliveries are kept for 30 days, and a project has up to 10 webhooks.

### MCP server

Unless `feature.mcp` is turned off, Thunderdome serves a [Model Context Protocol](https://modelcontextprotocol.io)
endpoint at `/api/mcp` (Streamable HTTP, stateless), so an AI agent can look at what a person's teams are doing, work
on their project work items, draw diagrams, read sketchboards and write wiki pages. It needs `config.allow_external_api`. When
`config.subscriptions_enabled` is on it is a paid feature: only people with an active subscription can use it, and
others get `REQUIRES_SUBSCRIBED_USER`.

- Agents sign in with the person's [API key](GUIDE.md), sent in the `X-API-Key` header, or with
  [OAuth](#oauth-sign-in-for-mcp) where `feature.mcp_oauth` is on. Session cookies are refused.
- Tools call the same routes as the REST API, so an agent can only do what its key's owner can, including the
  `config.external_api_verify_required` rule. The endpoint also refuses guests and global admins, whose keys would
  otherwise open every project of the instance.
- The key is the person's whole API key, not one for MCP alone, and keeps working on everything they can open. Keep it
  out of shared files, and delete it from your profile when it is no longer in use.
- Titles, descriptions, comments and notes were written by other people and reach the agent as they are stored. An agent
  that follows instructions planted in them could read one project and write into another, so connect agents you trust,
  and let them ask before they change things (`create_work_item`, `update_work_item`, `add_acceptance_criterion`, `update_acceptance_criterion`, `create_wiki_page`,
  `update_wiki_page` and the test tools that change something are marked as destructive for this).
- What the tools return, such as retro items, check-ins, work item comments and history, goes to the AI service the agent uses, so only connect
  agents that the people who wrote it would be fine with seeing it.
- The people tools show what the same person sees in the app: the organization's switches for roles, reporting lines
  and profiles, who may see the reporting lines, and the profile parts people hid all apply, and disabled members are
  left out. They return no contact details or email addresses.
- A request carrying several calls at once (a JSON-RPC batch) is refused.
- A request is at most 64 KB, or 1 MB when `feature.wiki` is on, so that a whole wiki page fits.

Which tools there are follows the features that are on:

| Tools                                                                                                          | Needs                 |
| -------------------------------------------------------------------------------------------------------------- | --------------------- |
| `list_organizations`, `list_departments`, `list_teams` (the person's, or an organization's, or a department's) | always                |
| `get_people_filters` (an organization's roles, departments and teams), `find_people` (by name, skill, level, mentor or role), `get_person` (title, roles, leads, reports and skills), all read only | `config.organizations_enabled` |
| `get_team_checkins` (a day, today when none is given)                                                          | always                |
| `get_team_report` (`metrics`, or `retro_trends` when Retrospectives are on)                                              | always                |
| `list_projects`, `get_project` (with its members, assignable users, labels), `list_project_updates`, `get_project_options`, `list_work_items` (or only the blocked), `get_work_item` (by ID or key, with its comments, links, acceptance criteria, objectives and initiatives), `get_work_item_history`, `find_work_items` (search, or the person's own), `get_sprints`, `get_releases`, `create_work_item`, `update_work_item`, `add_acceptance_criterion`, `update_acceptance_criterion` | `feature.project` |
| `get_project_report` (velocity, cycle time, card ages, work summary, epic timeline, sprint report, sprint burndown, forecast, tech debt, incidents, traceability, dependencies) | `feature.project` |
| `get_objectives` (with key results), `get_initiatives`, `get_services` (the service catalog), `get_incident` (with its timeline and actions) | `feature.project` |
| `list_sketchboards` (with a search), `get_sketchboard` (what is on the board now, without pen points, or styling other than color and dashes, a large board in parts), both read only | `feature.sketchboard` |
| `list_test_folders`, `list_test_cases`, `get_test_case`, `create_test_case`, `update_test_case`, `link_test_case` (to a work item), `list_test_plans`, `get_test_plan`, `create_test_plan`, `create_test_run`, `get_test_run`, `get_test_run_case`, `record_test_result` (nothing can be deleted or closed) | `feature.project` |
| `list_risks`, `get_risk`, `add_risk`, `update_risk`, `close_risk`, `reopen_risk` (the risk register, with the same permissions as the app)                     | `feature.risks`       |
| `list_poker_games`, `get_poker_game`                                                                           | `feature.poker`       |
| `list_retros`, `get_retro`                                                                                     | `feature.retro`       |
| `list_sprint_reviews`, `get_sprint_review`                                                                     | `feature.sprint_review` |
| `list_storyboards`, `get_storyboard`                                                                           | `feature.storyboard`  |
| `get_session_links` (the wiki pages, diagrams and sketchboards of a retro, storyboard, storyboard story or poker story), read only| any of the sessions, and `feature.wiki`, `feature.diagram` or `feature.sketchboard` |
| `list_team_health_checks`, `get_team_health_check`                                                             | `feature.health_check` |
| `search_wiki`, `list_wiki_pages`, `get_wiki_page`, `create_wiki_page`, `update_wiki_page`                      | `feature.wiki`        |

Only the work item, wiki page, test, diagram and risk tools change anything, and neither work items nor wiki pages can be deleted or moved.
The rest only read, so agents can see what teams are doing but not take part. The list tools for games, retrospectives, Sprint
Reviews and storyboards take a `teamId` to show only one team's.

Agents write the wikis the person can write, so not those they only view:

- `create_wiki_page` makes a Markdown page, at the top of the wiki or under another page.
- `update_wiki_page` needs the version of the page that was read. A page saved since is left as it is and returns
  `WIKI_PAGE_CHANGED`, so nothing is overwritten unseen.
- A page stays Markdown or rich text as it was. The Markdown sent for a rich text page is turned into rich text, and is
  refused when something would be lost: formatting of the page that Markdown can't hold (alignment, indents), or parts
  of the Markdown that rich text can't (footnotes, other HTML, lists that mix tasks and plain items). `get_wiki_page`
  gives a rich text page as Markdown too, to make the change in.
- People who have the page open to write aren't told of an agent's save, and see a conflict when they save.

Example client configuration:

```json
{
  "mcpServers": {
    "thunderdome": {
      "type": "http",
      "url": "https://thunderdome.example.com/api/mcp",
      "headers": { "X-API-Key": "<your API key>" }
    }
  }
}
```

#### OAuth sign-in for MCP

With `feature.mcp_oauth` on, a person adds only the server URL to their client, signs in to Thunderdome as usual
(including MFA and organization SSO), and allows the connection. It is **off by default**, as it opens new public
endpoints. It needs `feature.mcp` and `config.allow_external_api`.

People see their connected apps, and disconnect them, on the External Connections tab of their profile. Global admins
can do the same for any user from that user's page in the admin area. A disconnected app's next request is refused.

Before turning it on:

- Set `http.domain`, `http.secure_protocol` and `http.path_prefix` to the address people use. The addresses clients
  are given come from these, never from the request.
- Set your own `config.aes_hashkey`, which the key that encrypts codes and tokens is derived from.
- Clients on the web, such as Claude and ChatGPT, need Thunderdome reachable from the internet over HTTPS.
- Thunderdome needs to reach the internet over HTTPS, to fetch each app's Client ID Metadata Document. It doesn't use
  an HTTP proxy for this, and never connects to private, loopback or link-local addresses.
- With a path prefix, such as `/thunderdome`, your proxy must also send
  `/.well-known/oauth-authorization-server/thunderdome` to Thunderdome, unchanged.

How it works:

- Follows the [MCP authorization specification](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization):
  the authorization code flow with PKCE (`S256`), exact redirect URI matching, the `iss` response parameter,
  resource indicators, and discovery from the `WWW-Authenticate` header of `/api/mcp`.
- Apps identify themselves with a Client ID Metadata Document, which Claude, Claude Code and ChatGPT support, or
  register with Dynamic Client Registration (RFC 7591). Apps that need a client secret or ID entered by hand can't
  connect.
- Anyone who can reach the instance can register an app, which gives it no access until a person signs in and allows
  it. Registrations are rate limited, every one is a client without a secret, and redirect URIs must be HTTPS or a
  loopback address (`localhost`, `127.0.0.1` or `::1`), where any port is accepted. An app never connected is removed
  after 24 hours, and one that has been connected 90 days after its last connection stops being used.
- A connected app can do what an API key can over MCP, and nothing else: its tokens are refused by the REST API. The
  same people are refused: guests, global admins, unverified users where `config.external_api_verify_required` is on,
  and people without a subscription where subscriptions are on.
- Access tokens last 15 minutes. Refresh tokens are replaced on every use and last 30 days, so a connection ends after
  30 days unused. Using a replaced refresh token again ends the connection. Only hashes of tokens are stored.
- Connections also end when the person or a global admin disconnects the app, the app revokes its token, the person is disabled or deleted, their password is reset
  (changing it while signed in doesn't), or the organization's SSO they signed in through ends for them.

| Endpoint                                              | What it is                                 |
| ----------------------------------------------------- | ------------------------------------------ |
| `/.well-known/oauth-protected-resource`               | Protected resource metadata (RFC 9728)     |
| `/.well-known/oauth-authorization-server`             | Authorization server metadata (RFC 8414)   |
| `/oauth2/authorize`, `/oauth2/token`, `/oauth2/revoke` | Authorization, token and revocation      |
| `/oauth2/register`                                    | Dynamic Client Registration (RFC 7591)     |

### Uploaded avatars

With `feature.user_avatar_uploads` on, registered users can upload their own picture from their profile page, and it is
shown in place of their Gravatar or generated avatar. Turn it off to stop uploads and to show every avatar from the
avatar service again, whatever people uploaded before.

- The picture can be a PNG, JPEG, GIF or WebP file of at most 2 MB. The middle of it is kept as a square of 256 pixels
  in PNG, and nothing else of the file is, which removes where a photo was taken and all but the first frame of an
  animation.
- It is kept where [file storage](#file-storage) says, in the database unless set otherwise, and is covered by the
  `migrate-images` command and the sweep of files nothing points to.
- It can be seen by anyone who is signed in, and is removed when the user is deleted.
- With `config.subscriptions_enabled`, uploading needs an active subscription, which includes belonging to a subscribed
  team or organization. A picture already uploaded stays when a subscription ends, and the user and global admins can
  remove it. Admins remove one from the user's profile in the admin user list.

### Colors and logos for projects, teams, organizations and departments

Each of these has a color from the same palette as work item labels (gray and 17 others). It is gray unless set, shown
as a tile of initials (a colored project key for projects), and can be set by whoever can edit the project, team,
organization or department. In the API it is the `color` field; leaving it out of an update keeps the current one.

With `feature.logo_uploads` on, the same people can also upload a logo to show in place of the colored tile.

- The logo can be a PNG, JPEG, GIF or WebP file of at most 2 MB and 8000 pixels either way. It is scaled down to fit a
  256 pixel square, with transparent padding so none of it is cut off, and kept as a PNG.
- It is kept where [file storage](#file-storage) says, and is covered by the `migrate-images` command and the sweep of
  files nothing points to. It is removed along with what it belongs to, and is not inherited by teams or projects below.
- With `config.subscriptions_enabled`, uploading needs an active subscription of the project, team or organization. A
  logo already uploaded stays when a subscription ends, and the editors and global admins can remove it.
- Turning it off stops uploads only; logos already uploaded stay shown and can still be removed.

### Avatar Service configuration

Use the name from table below to configure a service - if not set, `gravatar` is used. Each service provides further
options which then can be configured by a user on the profile page. Once a service is configured, drop downs with the
different sprites become available. The table shows all supported services and their sprites.

The `none` option displays the user's initials (up to 2 letters) on a colored background. The color is automatically generated based on the user's ID for consistency. It can be used in two ways:
- As the server-wide `CONFIG_AVATAR_SERVICE` setting - all users will have initials avatars with no configuration options
- As a user-selectable option within other avatar services (gravatar, robohash, govatar) - users can choose `none` from their profile dropdown

| Name                    |                                                                                                              |                                                                                                              |                                                                                                 |                                                                                               |                                                                                             |                                                                                                |           |           |           |
|-------------------------|--------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------|-----------|-----------|-----------|
| `goadorable` (internal) |                                                                                                              |                                                                                                              |                                                                                                 |                                                                                               |                                                                                             |                                                                                                |           |           |           |
|                         | ![image](https://user-images.githubusercontent.com/846933/96212071-e4283d80-0f43-11eb-9f82-ff6c105f8b0a.png) |
| `govatar` (internal)    | male                                                                                                         | female                                                                                                       |                                                                                                 |                                                                                               |
|                         | ![image](https://user-images.githubusercontent.com/846933/96212029-ce1a7d00-0f43-11eb-9e53-8ca13ba9d4b1.png) | ![image](https://user-images.githubusercontent.com/846933/96212031-ceb31380-0f43-11eb-832b-b02c275317a5.png) |                                                                                                 |                                                                                               |
| `gravatar`              | mp                                                                                                           | identicon                                                                                                    | monsterid                                                                                       | wavatar                                                                                       | retro                                                                                       | robohash                                                                                       |           |           |           |
|                         | ![image](https://gravatar.com/avatar/ead26688-5148-4f3c-a35d-1b0117b4f2a9?s=48&d=mp&r=g)                     | ![image](https://gravatar.com/avatar/ead26688-5148-4f3c-a35d-1b0117b4f2a9?s=48&d=identicon&r=g)              | ![image](https://gravatar.com/avatar/ead26688-5148-4f3c-a35d-1b0117b4f2a9?s=48&d=monsterid&r=g) | ![image](https://gravatar.com/avatar/ead26688-5148-4f3c-a35d-1b0117b4f2a9?s=48&d=wavatar&r=g) | ![image](https://gravatar.com/avatar/ead26688-5148-4f3c-a35d-1b0117b4f2a9?s=48&d=retro&r=g) | ![image](https://gravatar.com/avatar/ead26688-5148-4f3c-a35d-1b0117b4f2a9?s=48&d=robohash&r=g) |           |           |           |
| `robohash`              | set1                                                                                                         | set2                                                                                                         | set3                                                                                            | set4                                                                                          |
|                         | ![image](https://robohash.org/ead26688-5148-4f3c-a35d-1b0117b4f2a9.png?set=set1&size=48x48)                  | ![image](https://robohash.org/ead26688-5148-4f3c-a35d-1b0117b4f2a9.png?set=set2&size=48x48)                  | ![image](https://robohash.org/ead26688-5148-4f3c-a35d-1b0117b4f2a9.png?set=set3&size=48x48)     | ![image](https://robohash.org/ead26688-5148-4f3c-a35d-1b0117b4f2a9.png?set=set4&size=48x48)   |
| `none`                  |                                                                                                              |                                                                                                              |                                                                                                 |                                                                                               |                                                                                             |                                                                                                |           |           |           |
|                         | ![image](img/avatar-none.png)                                                                                |
