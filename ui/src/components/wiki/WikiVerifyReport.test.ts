import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiVerifyReport from './WikiVerifyReport.svelte';

import type { WikiVerifyReportRow, WikiVerifySettings } from '../../types/wiki';

const wiki = '/api/teams/1/wiki';

const row = (overrides: Partial<WikiVerifyReportRow> = {}): WikiVerifyReportRow => ({
  id: 'p1',
  title: 'Runbook',
  icon: '',
  ownerName: 'Alice',
  status: 'expired',
  verifiedUntil: '2026-01-31',
  verifiedByName: 'Bob',
  ageDays: 45,
  labels: ['Ops'],
  ...overrides,
});

const ok = (data: unknown = {}) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup(rows: WikiVerifyReportRow[], options: { isAdmin?: boolean; settings?: WikiVerifySettings } = {}) {
  const xfetch = vi.fn((url: string, init?: any) => {
    if (url.startsWith(`${wiki}/verification/report`)) {
      return ok(rows);
    }
    if (url === `${wiki}/labels`) {
      return ok([{ id: 'l1', name: 'Ops', pages: 2 }]);
    }
    if (url === `${wiki}/verification/settings` && !init?.method) {
      return ok(options.settings ?? { clearChars: null, requiresApproval: false });
    }
    return ok();
  });
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(WikiVerifyReport, {
    wikiPath: wiki,
    basePath: '/team/1/wiki',
    isAdmin: options.isAdmin ?? false,
    xfetch: xfetch as any,
    notifications: notifications as any,
  });

  return { xfetch, notifications };
}

describe('the stale content report', () => {
  it('lists pages with their owner and age, each linking to the page', async () => {
    setup([row(), row({ id: 'p2', title: 'Policy', status: 'unverified', verifiedUntil: '', labels: [] })]);

    const rows = page.getByTestId('wiki-verify-row');
    await expect.element(rows.first()).toHaveTextContent('Runbook');
    await expect.element(rows.first()).toHaveTextContent('Alice');
    await expect.element(rows.first()).toHaveTextContent('45 days');
    await expect.element(rows.first()).toHaveTextContent('Ops');
    await expect.element(page.getByRole('link', { name: 'Runbook' })).toHaveAttribute('href', '/team/1/wiki/p1');
    await expect.element(rows.nth(1)).toHaveAttribute('data-status', 'unverified');
  });

  it('says so when everything is verified', async () => {
    setup([]);

    await expect.element(page.getByTestId('wiki-verify-none')).toHaveTextContent('Every page is verified.');
  });

  it('is narrowed by status and by label', async () => {
    const { xfetch } = setup([row()]);

    await expect.element(page.getByTestId('wiki-verify-row')).toBeVisible();
    await page.getByTestId('wiki-verify-status').selectOptions('expired');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${wiki}/verification/report?status=expired`));
    await page.getByTestId('wiki-verify-label').selectOptions('Ops');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${wiki}/verification/report?status=expired&label=Ops`));
  });

  it('lets only admins change how verification works', async () => {
    setup([row()]);
    await expect.element(page.getByTestId('wiki-verify-row')).toBeVisible();
    await expect.element(page.getByTestId('wiki-verify-settings')).not.toBeInTheDocument();
  });

  it('saves the settings an admin chooses', async () => {
    const { xfetch, notifications } = setup([row()], {
      isAdmin: true,
      settings: { clearChars: 150, requiresApproval: false },
    });

    await expect.element(page.getByTestId('wiki-verify-chars')).toHaveValue(150);
    await page.getByLabelText('A page must be approved before it can be verified').click();
    await page.getByTestId('wiki-verify-settings-save').click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${wiki}/verification/settings`, {
        method: 'PUT',
        body: { clearChars: 150, requiresApproval: true },
      }),
    );
    expect(notifications.success).toHaveBeenCalledWith('Settings saved');
  });
});
