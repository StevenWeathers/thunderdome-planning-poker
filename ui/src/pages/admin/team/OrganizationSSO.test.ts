import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import OrganizationSSO from './OrganizationSSO.svelte';
import { user } from '../../../stores';

vi.mock('../../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../../config')>();
  return { ...config, AppConfig: { ...config.AppConfig, OrganizationsEnabled: true } };
});

const status = {
  available: true,
  reasons: [],
  emailConfirmation: true,
  subscriptionRequired: false,
  allowedPrivateNetworks: 0,
};

const org = (overrides: Record<string, unknown> = {}) => ({
  organizationId: 'org-1',
  organizationName: 'Acme',
  issuerUrl: 'https://idp.acme.test/realm',
  enabled: true,
  enforced: true,
  tested: true,
  breakGlassName: 'Boss',
  subscribed: true,
  domainsVerified: 2,
  domainsFailing: 1,
  domainsPending: 0,
  linkedAccounts: 5,
  unlinkedAccounts: 3,
  createdAt: '2027-01-01T00:00:00Z',
  updatedAt: '2027-01-02T00:00:00Z',
  ...overrides,
});

const response = (data: unknown, meta: unknown = { count: 1 }) =>
  Promise.resolve({ json: () => Promise.resolve({ data, meta }) });

function renderPage(xfetch: any, notifications: any = { danger: vi.fn(), success: vi.fn(), warning: vi.fn() }) {
  render(OrganizationSSO, { xfetch, router: { route: vi.fn() }, notifications });
  return notifications;
}

describe('Admin organization SSO page', () => {
  beforeEach(() => {
    user.create({ id: 'admin-id', name: 'Admin', rank: 'ADMIN' } as any);
  });

  it('shows the instance status and each organization', async () => {
    const xfetch = vi.fn().mockReturnValue(response({ status, organizations: [org()] }));
    renderPage(xfetch);

    await expect.element(page.getByText('Organization SSO is available on this instance.')).toBeInTheDocument();
    await expect.element(page.getByRole('link', { name: 'Acme' })).toBeInTheDocument();
    await expect.element(page.getByText('idp.acme.test')).toBeInTheDocument();
    await expect.element(page.getByText('2 verified, 1 failing, 0 pending')).toBeInTheDocument();
    await expect.element(page.getByText('5 linked, 3 not linked')).toBeInTheDocument();
    await expect.element(page.getByText('Required', { exact: true })).toBeInTheDocument();
  });

  it('lists why SSO is unavailable', async () => {
    const xfetch = vi
      .fn()
      .mockReturnValue(
        response(
          { status: { ...status, available: false, reasons: ['disabled', 'aes_key'] }, organizations: [] },
          { count: 0 },
        ),
      );
    renderPage(xfetch);

    await expect.element(page.getByText('It is switched off (auth.org_sso.enabled).')).toBeInTheDocument();
    await expect.element(page.getByText(/AES key/)).toBeInTheDocument();
    await expect.element(page.getByText('No organization has set up SSO.')).toBeInTheDocument();
  });

  it('stops requiring SSO only after confirming, then reloads', async () => {
    const xfetch = vi
      .fn()
      .mockImplementation((url: string) =>
        url.includes('/sso/unenforce') ? Promise.resolve({}) : response({ status, organizations: [org()] }),
      );
    const notifications = renderPage(xfetch);

    await page.getByTestId('org-sso-unenforce-org-1').click();
    expect(xfetch).not.toHaveBeenCalledWith('/api/admin/organizations/org-1/sso/unenforce', { method: 'POST' });

    await page.getByRole('button', { name: 'Stop requiring' }).last().click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/admin/organizations/org-1/sso/unenforce', { method: 'POST' }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('SSO is no longer required.'));
  });

  it('offers only the actions that apply', async () => {
    const xfetch = vi.fn().mockReturnValue(
      response({
        status,
        organizations: [org({ enforced: false }), org({ organizationId: 'org-2', enabled: false, enforced: false })],
      }),
    );
    renderPage(xfetch);

    await expect.element(page.getByTestId('org-sso-disable-org-1')).toBeInTheDocument();
    expect(page.getByTestId('org-sso-unenforce-org-1').query()).toBeNull();
    expect(page.getByTestId('org-sso-disable-org-2').query()).toBeNull();
  });
});
