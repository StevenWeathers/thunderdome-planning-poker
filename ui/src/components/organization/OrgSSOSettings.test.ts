import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import OrgSSOSettings from './OrgSSOSettings.svelte';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));
const refused = (status: number, error: string) =>
  Promise.reject([new Error(error), new Response(JSON.stringify({ error }), { status })]);

const config = {
  organizationId: 'o1',
  issuerUrl: 'https://idp.example.org',
  clientId: 'client',
  clientSecretSet: true,
  enabled: false,
  enforced: false,
  breakGlassUserId: null,
  tested: true,
  testedAt: '2026-12-01T00:00:00Z',
  createdAt: '2026-12-01T00:00:00Z',
  updatedAt: '2026-12-01T00:00:00Z',
};
const pendingDomain = {
  id: 'd1',
  domain: 'example.org',
  recordName: '_thunderdome-challenge.example.org',
  recordValue: 'thunderdome-domain-verification=abc',
  status: 'pending',
  verifiedAt: null,
  lastCheckedAt: null,
  failingSince: null,
  createdAt: '2026-12-01T00:00:00Z',
};

function setup(settings: any, handle: (url: string, init?: any) => Promise<any> | undefined = () => undefined) {
  const xfetch = vi.fn((url: string, init?: any) => {
    const handled = handle(url, init);
    if (handled) return handled;
    if (url === '/api/organizations/o1/sso' && !init) return respond(settings);
    if (url.startsWith('/api/organizations/o1/users')) {
      return respond([
        { id: 'a1', name: 'Admin', email: 'admin@example.org', role: 'ADMIN' },
        { id: 'm1', name: 'Member', email: 'member@example.org', role: 'MEMBER' },
      ]);
    }
    if (url.startsWith('/api/organizations/o1/sso/audit')) return respond([]);
    return respond({});
  });
  const notes = notifications();
  const navigate = vi.fn();
  render(OrgSSOSettings, { xfetch, notifications: notes, organizationId: 'o1', navigate });

  return { xfetch, notes, navigate };
}

describe('OrgSSOSettings', () => {
  it('creates a configuration, showing the redirect URI to register', async () => {
    const { xfetch, notes } = setup({
      config: null,
      domains: [],
      redirectUri: 'https://app.test/oauth/org/o1/callback',
      emailConfirmation: true,
    });

    await expect.element(page.getByTestId('org-sso-redirect')).toHaveValue('https://app.test/oauth/org/o1/callback');
    expect(page.getByTestId('org-sso-test').query()).toBeNull();

    await userEvent.fill(page.getByTestId('org-sso-issuer'), 'https://idp.example.org');
    await userEvent.fill(page.getByTestId('org-sso-client-id'), 'client');
    await userEvent.fill(page.getByTestId('org-sso-client-secret'), 'secret');
    await userEvent.click(page.getByTestId('org-sso-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/sso', {
        method: 'PUT',
        body: { issuerUrl: 'https://idp.example.org', clientId: 'client', clientSecret: 'secret' },
      }),
    );
    await vi.waitFor(() => expect(notes.success).toHaveBeenCalledWith('SSO settings saved'));
  });

  it('never shows the stored secret, and keeps the issuer fixed while SSO is on', async () => {
    setup({ config: { ...config, enabled: true }, domains: [], redirectUri: '', emailConfirmation: true });

    await expect.element(page.getByTestId('org-sso-issuer')).toHaveValue('https://idp.example.org');
    await expect.element(page.getByTestId('org-sso-issuer')).toHaveAttribute('readonly');
    await expect.element(page.getByTestId('org-sso-client-secret')).toHaveValue('');
  });

  it('lets the issuer change while SSO is off', async () => {
    const { xfetch } = setup({ config, domains: [], redirectUri: '', emailConfirmation: true });

    await expect.element(page.getByTestId('org-sso-issuer')).not.toHaveAttribute('readonly');
    expect(page.getByTestId('org-sso-issuer-no-email').query()).toBeNull();
    await userEvent.fill(page.getByTestId('org-sso-issuer'), 'https://new-idp.example.org');
    await userEvent.fill(page.getByTestId('org-sso-client-secret'), 'new-secret');
    await userEvent.click(page.getByTestId('org-sso-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/sso', {
        method: 'PUT',
        body: { issuerUrl: 'https://new-idp.example.org', clientId: 'client', clientSecret: 'new-secret' },
      }),
    );
  });

  it('warns that members can’t move to a new issuer without email', async () => {
    setup({ config, domains: [], redirectUri: '', emailConfirmation: false });

    await expect.element(page.getByTestId('org-sso-issuer-no-email')).toBeInTheDocument();
  });

  it('shows how many accounts haven’t linked yet', async () => {
    setup({ config, domains: [], redirectUri: '', emailConfirmation: true, unlinkedAccounts: 3 });

    await expect.element(page.getByTestId('org-sso-unlinked')).toHaveTextContent('not yet linked to SSO: 3');
  });

  it('keeps API keys when turning SSO off, unless asked to revoke them', async () => {
    const { xfetch } = setup({
      config: { ...config, enabled: true },
      domains: [],
      redirectUri: '',
      emailConfirmation: true,
    });

    expect(page.getByTestId('org-sso-revoke-keys').query()).toBeNull();
    await userEvent.click(page.getByTestId('org-sso-enabled'));
    await userEvent.click(page.getByTestId('org-sso-revoke-keys'));
    await userEvent.click(page.getByTestId('org-sso-status-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/sso/status', {
        method: 'PATCH',
        body: { enabled: false, enforced: false, breakGlassUserId: '', revokeApiKeys: true },
      }),
    );
  });

  it('explains an error code the server refused with', async () => {
    const { notes } = setup({ config: null, domains: [], redirectUri: '', emailConfirmation: true }, (url, init) =>
      url === '/api/organizations/o1/sso' && init?.method === 'PUT'
        ? refused(400, 'ORG_SSO_ISSUER_INVALID')
        : undefined,
    );

    await userEvent.fill(page.getByTestId('org-sso-issuer'), 'https://internal.example');
    await userEvent.fill(page.getByTestId('org-sso-client-id'), 'client');
    await userEvent.fill(page.getByTestId('org-sso-client-secret'), 'secret');
    await userEvent.click(page.getByTestId('org-sso-save'));

    await vi.waitFor(() =>
      expect(notes.danger).toHaveBeenCalledWith(
        'The issuer URL must be an HTTPS identity provider that answers OpenID Connect discovery.',
      ),
    );
  });

  it('starts a test sign in at the identity provider', async () => {
    const { navigate } = setup({ config, domains: [], redirectUri: '', emailConfirmation: true }, url =>
      url === '/api/organizations/o1/sso/test' ? respond({ authorizeUrl: 'https://idp.example.org/auth' }) : undefined,
    );

    await userEvent.click(page.getByTestId('org-sso-test'));

    await vi.waitFor(() => expect(navigate).toHaveBeenCalledWith('https://idp.example.org/auth'));
  });

  it('requires a break-glass admin to require SSO', async () => {
    const { xfetch } = setup({ config, domains: [], redirectUri: '', emailConfirmation: true });

    await userEvent.click(page.getByTestId('org-sso-enabled'));
    await userEvent.click(page.getByTestId('org-sso-enforced'));
    await expect.element(page.getByTestId('org-sso-break-glass')).toBeInTheDocument();
    await userEvent.selectOptions(page.getByTestId('org-sso-break-glass'), 'a1');
    await userEvent.click(page.getByTestId('org-sso-status-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/sso/status', {
        method: 'PATCH',
        body: { enabled: true, enforced: true, breakGlassUserId: 'a1', revokeApiKeys: false },
      }),
    );
    // only organization admins can be the break-glass account
    expect(page.getByRole('option', { name: /Member/ }).query()).toBeNull();
  });

  it('shows a pending domain its TXT record, and verifies it', async () => {
    const { xfetch } = setup({ config, domains: [pendingDomain], redirectUri: '', emailConfirmation: false });

    await expect.element(page.getByText('_thunderdome-challenge.example.org')).toBeInTheDocument();
    await expect.element(page.getByText('thunderdome-domain-verification=abc')).toBeInTheDocument();
    await expect.element(page.getByText('This server can’t send email', { exact: false })).toBeInTheDocument();

    await userEvent.click(page.getByTestId('org-sso-domain-verify'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/sso/domains/d1/verify', { method: 'POST' }),
    );
  });
});
