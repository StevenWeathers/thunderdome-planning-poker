import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiDecisionLog from './WikiDecisionLog.svelte';

import type { WikiDecisionRow } from '../../types/wiki';

const wiki = '/api/teams/1/wiki';

const row = (overrides: Partial<WikiDecisionRow> = {}): WikiDecisionRow => ({
  pageId: 'p1',
  number: 1,
  title: 'Use Postgres',
  icon: '',
  status: 'accepted',
  date: '2026-12-01',
  ownerName: 'Alice',
  labels: ['Data'],
  supersededByNumber: 0,
  ...overrides,
});

const ok = (data: unknown = {}) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup(rows: WikiDecisionRow[], canWrite = true) {
  const xfetch = vi.fn((url: string) => {
    if (url.startsWith(`${wiki}/decisions`)) {
      return ok(rows);
    }
    if (url === `${wiki}/labels`) {
      return ok([{ id: 'l1', name: 'Data', pages: 2 }]);
    }
    return ok();
  });
  const onNew = vi.fn();
  render(WikiDecisionLog, {
    wikiPath: wiki,
    basePath: '/team/1/wiki',
    canWrite,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    onNew,
  });

  return { xfetch, onNew };
}

describe('the decision log', () => {
  it('lists the records with number, status, date and owner, each linking to its page', async () => {
    setup([row(), row({ pageId: 'p2', number: 2, title: 'Use Kafka', status: 'superseded', supersededByNumber: 3 })]);

    const rows = page.getByTestId('wiki-decision-row');
    await expect.element(rows.first()).toHaveTextContent('ADR-1');
    await expect.element(rows.first()).toHaveTextContent('Use Postgres');
    await expect.element(rows.first()).toHaveTextContent('Accepted');
    await expect.element(rows.first()).toHaveTextContent('Alice');
    await expect.element(rows.first()).toHaveTextContent('Data');
    await expect.element(page.getByRole('link', { name: 'Use Postgres' })).toHaveAttribute('href', '/team/1/wiki/p1');
    await expect.element(rows.nth(1)).toHaveAttribute('data-status', 'superseded');
    await expect.element(rows.nth(1)).toHaveTextContent('ADR-3');
  });

  it('says so when there are none', async () => {
    setup([]);

    await expect.element(page.getByTestId('wiki-decision-none')).toHaveTextContent('No decision records yet.');
  });

  it('is narrowed by status and by label', async () => {
    const { xfetch } = setup([row()]);
    await expect.element(page.getByTestId('wiki-decision-row')).toBeVisible();

    await page.getByTestId('wiki-decision-filter-status').selectOptions('accepted');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${wiki}/decisions?status=accepted`));
    await page.getByTestId('wiki-decision-filter-label').selectOptions('Data');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${wiki}/decisions?status=accepted&label=Data`));
  });

  it('starts a new record for those who can write', async () => {
    const { onNew } = setup([row()]);

    await page.getByTestId('wiki-decision-new').click();
    expect(onNew).toHaveBeenCalled();
  });

  it('does not offer a new record to readers', async () => {
    setup([row()], false);

    await expect.element(page.getByTestId('wiki-decision-row')).toBeVisible();
    await expect.element(page.getByTestId('wiki-decision-new')).not.toBeInTheDocument();
  });
});
