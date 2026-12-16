import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiRunbookList from './WikiRunbookList.svelte';

import type { WikiRunbookRow } from '../../types/wiki';

const wiki = '/api/teams/1/wiki';

const row = (overrides: Partial<WikiRunbookRow> = {}): WikiRunbookRow => ({
  pageId: 'p1',
  title: 'Restart checkout',
  icon: '',
  severity: 'sev1',
  lastTestedOn: '2026-12-01',
  testedDays: 12,
  verification: 'verified',
  verifiedUntil: '',
  ownerName: 'Alice',
  labels: ['Payments'],
  services: [{ id: 's1', name: 'Checkout', lifecycle: 'production', path: '/team/1/services/s1' }],
  ...overrides,
});

const ok = (data: unknown = {}) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup(rows: WikiRunbookRow[], canWrite = true) {
  const xfetch = vi.fn((url: string) => {
    if (url.startsWith(`${wiki}/runbooks?`)) {
      return ok(rows);
    }
    if (url === `${wiki}/runbooks/services`) {
      return ok([{ id: 's1', name: 'Checkout', lifecycle: 'production', path: '/team/1/services/s1' }]);
    }
    if (url === `${wiki}/labels`) {
      return ok([{ id: 'l1', name: 'Payments', pages: 2 }]);
    }
    return ok();
  });
  const onNew = vi.fn();
  render(WikiRunbookList, {
    wikiPath: wiki,
    basePath: '/team/1/wiki',
    canWrite,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    onNew,
  });

  return { xfetch, onNew };
}

describe('the runbook list', () => {
  it('lists the runbooks with severity, when tested, verification and services', async () => {
    setup([
      row(),
      row({ pageId: 'p2', title: 'Flush the cache', severity: '', lastTestedOn: '', testedDays: -1, services: [] }),
    ]);

    const rows = page.getByTestId('wiki-runbook-row');
    await expect.element(rows.first()).toHaveTextContent('Restart checkout');
    await expect.element(rows.first()).toHaveTextContent('SEV1');
    await expect.element(rows.first()).toHaveTextContent('Checkout');
    await expect.element(rows.first()).toHaveTextContent('Alice');
    await expect
      .element(page.getByRole('link', { name: 'Restart checkout' }))
      .toHaveAttribute('href', '/team/1/wiki/p1');
    await expect
      .element(page.getByRole('link', { name: 'Checkout', exact: true }))
      .toHaveAttribute('href', '/team/1/services/s1');
    await expect.element(page.getByTestId('wiki-verify-badge').first()).toHaveAttribute('data-status', 'verified');
  });

  it('marks a runbook that was never tested, or not lately', async () => {
    setup([row({ testedDays: 200 }), row({ pageId: 'p2', title: 'Never', lastTestedOn: '', testedDays: -1 })]);

    const tested = page.getByTestId('wiki-runbook-row-tested');
    await expect.element(tested.first()).toHaveAttribute('data-stale', 'true');
    await expect.element(tested.nth(1)).toHaveTextContent('Never tested');
  });

  it('says so when there are none', async () => {
    setup([]);

    await expect.element(page.getByTestId('wiki-runbook-none')).toHaveTextContent('No runbooks yet.');
  });

  it('is narrowed by service, label and severity', async () => {
    const { xfetch } = setup([row()]);
    await expect.element(page.getByTestId('wiki-runbook-row')).toBeVisible();

    await page.getByTestId('wiki-runbook-filter-service').selectOptions('s1');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${wiki}/runbooks?service=s1`));
    await page.getByTestId('wiki-runbook-filter-label').selectOptions('Payments');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${wiki}/runbooks?service=s1&label=Payments`));
    await page.getByTestId('wiki-runbook-filter-severity').selectOptions('sev1');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${wiki}/runbooks?service=s1&label=Payments&severity=sev1`),
    );
  });

  it('lists the runbooks that are for no service', async () => {
    const { xfetch } = setup([row({ services: [] })]);

    await page.getByTestId('wiki-runbook-filter-service').selectOptions('none');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${wiki}/runbooks?service=none`));
  });

  it('reports the runbooks not tested in 90 days', async () => {
    const { xfetch } = setup([row({ testedDays: -1, lastTestedOn: '' })]);

    await page.getByTestId('wiki-runbook-filter-untested').click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${wiki}/runbooks?untestedDays=90`));
  });

  it('starts a new runbook for those who can write', async () => {
    const { onNew } = setup([row()]);

    await page.getByTestId('wiki-runbook-new').click();
    expect(onNew).toHaveBeenCalled();
  });

  it('does not offer a new runbook to viewers', async () => {
    setup([row()], false);

    await expect.element(page.getByTestId('wiki-runbook-row')).toBeVisible();
    expect(page.getByTestId('wiki-runbook-new').query()).toBeNull();
  });
});
