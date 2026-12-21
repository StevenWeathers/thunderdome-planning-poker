import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import OrgReportingList from './OrgReportingList.svelte';
import { countBelow } from './reportsBelow';

const link = (userId: string, leadId: string, isPrimary = true) => ({ userId, leadId, isPrimary }) as any;

describe('countBelow', () => {
  it('follows primary links only', () => {
    const below = countBelow([link('b', 'a'), link('c', 'b'), link('d', 'a', false)]);

    expect(below('a')).toBe(2);
    expect(below('c')).toBe(0);
  });
});

function renderList(canManage = true, links: unknown[] = []) {
  const data: Record<string, unknown> = {
    '/org/users?limit=1000&offset=0': [
      { id: 'a', name: 'Ada' },
      { id: 'b', name: 'Bo' },
    ],
    '/org/reporting-links': links,
    '/org/user-roles': [{ userId: 'a', roleId: 'r1', name: 'Manager', isPrimary: true }],
    '/org/roles': [{ id: 'r1', name: 'Manager', kind: 'reporting' }],
    '/org/structure-log': [],
    '/org/structure': { enabled: true, treeAdminsOnly: false },
  };
  const xfetch = vi.fn((url: string, _options?: any) =>
    Promise.resolve({ json: () => Promise.resolve({ data: data[url] }) }),
  );
  render(OrgReportingList, {
    props: {
      xfetch: xfetch as any,
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
      apiPrefix: '/org',
      canManage,
    },
  });

  return xfetch;
}

describe('OrgReportingList', () => {
  it('sets who the selected members report to', async () => {
    const xfetch = renderList();

    await page.getByRole('checkbox', { name: 'Bo' }).click();
    await page.getByTestId('org-reporting-assign').click();
    await page.getByRole('combobox', { name: 'Reports to or is supported by' }).selectOptions('a');
    await page.getByTestId('org-reporting-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/org/reporting-links', {
        body: { userIds: ['b'], leadId: 'a', roleId: 'r1', primary: true },
      }),
    );
  });

  it('grants a lead the reviews from before their line', async () => {
    const xfetch = renderList(
      true,
      [
        { id: 'l1', userId: 'b', userName: 'Bo', leadId: 'a', leadName: 'Ada', roleKind: 'reporting', isPrimary: true },
      ].map(l => ({ ...l, startedAt: '2027-01-01T00:00:00Z', reviewHistory: false })),
    );

    await page.getByRole('button', { name: 'Allow earlier reviews: Bo, Ada' }).click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/org/reporting-links/l1/review-history', { method: 'PUT' }),
    );
  });

  it('marks a disabled lead', async () => {
    renderList(true, [
      {
        id: 'l1',
        userId: 'b',
        userName: 'Bo',
        leadId: 'a',
        leadName: 'Ada',
        roleKind: 'reporting',
        isPrimary: true,
        startedAt: '2027-01-01T00:00:00Z',
        leadDisabled: true,
      },
    ]);

    await expect.element(page.getByTestId('org-reporting-link').getByTestId('member-disabled')).toBeVisible();
  });

  it('says why a line the identity provider keeps is not ended', async () => {
    const danger = vi.fn();
    const data: Record<string, unknown> = {
      '/org/users?limit=1000&offset=0': [{ id: 'b', name: 'Bo' }],
      '/org/reporting-links': [
        {
          id: 'l1',
          userId: 'b',
          userName: 'Bo',
          leadId: 'a',
          leadName: 'Ada',
          roleKind: 'reporting',
          isPrimary: false,
          startedAt: '2027-01-01T00:00:00Z',
        },
      ],
      '/org/user-roles': [],
      '/org/roles': [],
      '/org/structure-log': [],
      '/org/structure': {},
    };
    const xfetch = vi.fn((url: string, options?: any) =>
      options?.method
        ? Promise.reject([new Error(), new Response('{"error":"SCIM_MANAGED_FIELD"}', { status: 409 })])
        : Promise.resolve(new Response(JSON.stringify({ data: data[url] }))),
    );
    render(OrgReportingList, {
      props: { xfetch, notifications: { success: vi.fn(), danger } as any, apiPrefix: '/org', canManage: true },
    });

    await page.getByRole('button', { name: /Make primary/ }).click();

    await vi.waitFor(() => expect(danger).toHaveBeenCalledWith('Your identity provider keeps this. Change it there.'));
  });

  it('offers no changes to members', async () => {
    renderList(false);

    await expect.element(page.getByText('Ada')).toBeVisible();
    await expect.element(page.getByTestId('org-reporting-assign')).not.toBeInTheDocument();
  });
});
