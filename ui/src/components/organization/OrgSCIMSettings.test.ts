import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import OrgSCIMSettings from './OrgSCIMSettings.svelte';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));

const config = {
  organizationId: 'o1',
  tokenCreatedDate: '2026-12-01T00:00:00Z',
  lastUsedDate: null,
  appliedDate: null,
  reportingRoleId: '',
};
const status = { config, ready: true, baseUrl: 'https://app.test/api/scim/v2' };
const role = {
  id: 'r1',
  name: 'Manager',
  kind: 'reporting',
  canRequestFeedback: false,
  canWriteReviews: true,
  reviewAccess: 'direct',
};

function setup(responses: Record<string, any> = {}) {
  const data: Record<string, any> = {
    '/api/organizations/o1/scim': status,
    '/api/organizations/o1/roles': [role, { ...role, id: 'r2', name: 'Mentor', kind: 'support' }],
    '/api/organizations/o1/scim/waiting': [],
    '/api/organizations/o1/scim/log?limit=50&offset=0': [],
    ...responses,
  };
  const xfetch = vi.fn((url: string, init?: any) => {
    // a saved setting is what the next read returns
    if (init?.method === 'PUT' && url === '/api/organizations/o1/scim') {
      data[url] = { ...data[url], config: { ...data[url].config, ...init.body } };
    }
    return respond(!init && url in data ? data[url] : {});
  });
  const notes = notifications();
  render(OrgSCIMSettings, { xfetch, notifications: notes, organizationId: 'o1' });

  return { xfetch, notes };
}

describe('OrgSCIMSettings', () => {
  it('needs SSO and a verified domain to be turned on', async () => {
    setup({ '/api/organizations/o1/scim': { config: null, ready: false, baseUrl: '' } });

    await expect.element(page.getByTestId('org-scim-not-ready')).toBeVisible();
    expect(page.getByTestId('org-scim-token-create').query()).toBeNull();
  });

  it('previews the first sync before applying it', async () => {
    const { xfetch } = setup({
      '/api/organizations/o1/scim/preview': {
        version: 'v1',
        actions: [
          {
            kind: 'manager',
            roleId: 'r1',
            givesRole: true,
            name: 'Ann',
            email: 'ann@example.org',
            from: 'b',
            fromName: 'Bo',
            toName: 'Cy',
          },
          { kind: 'skip', name: 'Di', email: 'di@example.org', reason: 'department_unmatched', to: 'Legal' },
        ],
        unmatchedDepartments: ['Legal'],
        overLimit: true,
      },
    });

    await userEvent.click(page.getByTestId('org-scim-preview'));

    await expect.element(page.getByTestId('org-scim-actions')).toHaveTextContent('Replace primary lead Bo with Cy');
    await expect.element(page.getByTestId('org-scim-actions')).toHaveTextContent('No department named Legal');
    await expect.element(page.getByTestId('org-scim-actions')).toHaveTextContent('They are given this role');
    await expect.element(page.getByTestId('org-scim-unmatched')).toHaveTextContent('Legal');
    await expect.element(page.getByTestId('org-scim-over-limit')).toBeVisible();

    await userEvent.click(page.getByTestId('org-scim-apply'));
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/scim/apply', {
        method: 'POST',
        body: { version: 'v1' },
      }),
    );
  });

  it('shows the review access the picked reporting role grants', async () => {
    const { xfetch } = setup();

    await userEvent.selectOptions(page.getByTestId('org-scim-role'), 'r1');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/scim', {
        method: 'PUT',
        body: { reportingRoleId: 'r1' },
      }),
    );
    // the settings are read again after saving, and have to keep the role
    await vi.waitFor(() =>
      expect(xfetch.mock.calls.filter(([url]) => url === '/api/organizations/o1/scim/waiting')).toHaveLength(2),
    );
    await expect.element(page.getByTestId('org-scim-role-access')).toBeVisible();
  });

  it('approves the held users it was told to', async () => {
    const { xfetch } = setup({
      '/api/organizations/o1/scim': { ...status, config: { ...config, appliedDate: '2026-12-02T00:00:00Z' } },
      '/api/organizations/o1/scim/waiting': [
        { id: 's1', userName: 'ann', name: 'Ann', held: true, deleted: false, issue: '' },
        { id: 's2', userName: 'bo', name: 'Bo', held: true, deleted: true, issue: '' },
      ],
    });

    await userEvent.click(page.getByRole('checkbox', { name: /Ann/ }));
    await userEvent.click(page.getByTestId('org-scim-approve'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/scim/approve', {
        method: 'POST',
        body: { ids: ['s1'] },
      }),
    );
  });
});
