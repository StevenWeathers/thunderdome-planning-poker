import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiDecisionPanel from './WikiDecisionPanel.svelte';

import type { WikiDecision } from '../../types/wiki';

const path = '/api/teams/1/wiki/pages/p1/decision';
const logPath = '/api/teams/1/wiki/decisions';

const decision = (overrides: Partial<WikiDecision> = {}): WikiDecision => ({
  number: 4,
  status: 'accepted',
  decidedOn: '2026-12-01',
  supersedes: null,
  supersededBy: [],
  ...overrides,
});

function setup(value: WikiDecision | null, options: { canManage?: boolean; fail?: number } = {}) {
  const xfetch = vi.fn((url: string, init?: any) => {
    if (url === logPath) {
      return Promise.resolve({
        json: () =>
          Promise.resolve({
            data: [
              { pageId: 'p1', number: 4, title: 'Itself', status: 'accepted', labels: [] },
              { pageId: 'p0', number: 2, title: 'Old way', status: 'accepted', labels: [] },
            ],
          }),
      });
    }
    if (init?.method && options.fail) {
      return Promise.reject([new Error('no'), { status: options.fail }]);
    }
    return Promise.resolve({ json: () => Promise.resolve({ data: {} }) });
  });
  const notifications = { danger: vi.fn(), success: vi.fn() };
  const onChange = vi.fn();
  render(WikiDecisionPanel, {
    path,
    logPath,
    basePath: '/team/1/wiki',
    pageId: 'p1',
    decision: value,
    canManage: options.canManage ?? true,
    xfetch: xfetch as any,
    notifications: notifications as any,
    onChange,
  });

  return { xfetch, notifications, onChange };
}

describe('a decision record on a page', () => {
  it('shows its number, status and date', async () => {
    setup(decision());

    await expect.element(page.getByTestId('wiki-decision-number')).toHaveTextContent('ADR-4');
    await expect.element(page.getByTestId('wiki-decision-badge')).toHaveTextContent('Accepted');
    await expect.element(page.getByTestId('wiki-decision-date')).toBeVisible();
  });

  it('shows a banner pointing to the record that replaced it', async () => {
    setup(
      decision({
        status: 'superseded',
        supersededBy: [{ pageId: 'p9', number: 9, title: 'New way', status: 'accepted' }],
      }),
    );

    await expect.element(page.getByTestId('wiki-decision-superseded')).toHaveTextContent('Superseded by');
    await expect.element(page.getByTestId('wiki-decision-superseded-link')).toHaveAttribute('href', '/team/1/wiki/p9');
    await expect.element(page.getByTestId('wiki-decision-superseded-link')).toHaveTextContent('ADR-9 New way');
  });

  it('links to the record it replaces', async () => {
    setup(decision({ supersedes: { pageId: 'p0', number: 2, title: 'Old way', status: 'superseded' } }));

    await expect.element(page.getByRole('link', { name: 'ADR-2 Old way' })).toHaveAttribute('href', '/team/1/wiki/p0');
  });

  it('changes the record, choosing what it replaces from the others', async () => {
    const { xfetch, onChange } = setup(decision());

    await page.getByTestId('wiki-decision-edit').click();
    await page.getByTestId('wiki-decision-status').selectOptions('deprecated');
    await page.getByTestId('wiki-decision-supersedes').selectOptions('p0');
    await page.getByTestId('wiki-decision-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(path, {
        method: 'PUT',
        body: { status: 'deprecated', decidedOn: '2026-12-01', supersedesId: 'p0' },
      }),
    );
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('does not offer the record itself as what it replaces', async () => {
    setup(decision());

    await page.getByTestId('wiki-decision-edit').click();
    await expect.element(page.getByRole('option', { name: 'ADR-2 Old way' })).toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'ADR-4 Itself' })).not.toBeInTheDocument();
  });

  it('makes a plain page a record', async () => {
    const { xfetch } = setup(null);

    await page.getByTestId('wiki-decision-make').click();
    await page.getByTestId('wiki-decision-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(path, {
        method: 'PUT',
        body: { status: 'proposed', decidedOn: '', supersedesId: '' },
      }),
    );
  });

  it('says why a record with reviewers can not be accepted yet', async () => {
    const { notifications } = setup(decision({ status: 'proposed', decidedOn: '' }), { fail: 409 });

    await page.getByTestId('wiki-decision-edit').click();
    await page.getByTestId('wiki-decision-status').selectOptions('accepted');
    await page.getByTestId('wiki-decision-save').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('approved it')));
  });

  it('stops being a record when asked', async () => {
    const { xfetch, onChange } = setup(decision());

    await page.getByTestId('wiki-decision-edit').click();
    await page.getByTestId('wiki-decision-remove').click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(path, { method: 'DELETE' }));
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('can not be changed by readers, who are not offered to make one either', async () => {
    setup(decision(), { canManage: false });
    await expect.element(page.getByTestId('wiki-decision-number')).toBeVisible();
    await expect.element(page.getByTestId('wiki-decision-edit')).not.toBeInTheDocument();
  });

  it('offers readers nothing on a plain page', async () => {
    setup(null, { canManage: false });

    await expect.element(page.getByTestId('wiki-decision-make')).not.toBeInTheDocument();
  });
});
