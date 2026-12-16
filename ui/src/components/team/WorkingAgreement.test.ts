import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import WorkingAgreement from './WorkingAgreement.svelte';
import { user } from '../../stores';

import type { AgreementVersion, TeamAgreement } from '../../types/agreement';

const person = (id: string, name: string) => ({ id, name, avatar: 'abyss', gravatarHash: '', pictureUrl: '' });
const items = [
  { id: 'a', title: 'Be on time', text: 'Or say so', category: 'meetings' as const },
  { id: 'b', title: 'Review within a day', text: '', category: 'quality' as const },
];
const base: TeamAgreement = {
  teamId: 't1',
  version: 2,
  items,
  updatedBy: person('u2', 'Alex'),
  updatedAt: '2026-12-01T12:00:00Z',
  members: [
    { ...person('u1', 'Sam'), acknowledged: false, acknowledgedAt: null },
    { ...person('u2', 'Alex'), acknowledged: true, acknowledgedAt: '2026-12-01T12:00:00Z' },
  ],
  reviewMonths: 3,
  retroPrompt: false,
  nextReviewOn: '2027-03-01',
  reviewDue: false,
  lastReviewedBy: null,
  lastReviewedAt: null,
};
const none: TeamAgreement = { ...base, version: 0, items: [], updatedBy: null, updatedAt: null, members: [] };
const versions: AgreementVersion[] = [
  {
    version: 2,
    note: 'From the retro',
    createdBy: person('u2', 'Alex'),
    createdAt: '2026-12-01T12:00:00Z',
    changes: [
      { kind: 'changed', item: items[0], before: { ...items[0], title: 'Be there' } },
      { kind: 'removed', item: { id: 'c', title: 'No meetings on Friday', text: '', category: 'meetings' } },
    ],
  },
];

function setup(agreement: TeamAgreement = base, props: Record<string, any> = {}, failure?: number) {
  const xfetch = vi.fn((url: string, options?: any) => {
    if (options && failure) {
      return Promise.reject([new Error('failed'), { status: failure }]);
    }
    const data = url.includes('/versions') ? versions : agreement;
    return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: 3 } }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn() } as any;
  render(WorkingAgreement, {
    xfetch: xfetch as any,
    notifications,
    api: '/api/teams/t1/agreement',
    canWrite: true,
    ...props,
  });

  return { xfetch, notifications };
}

describe('WorkingAgreement', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('shows what was agreed and who acknowledged it', async () => {
    setup();

    await expect.element(page.getByTestId('agreement-item').first()).toHaveTextContent('Be on time Meetings Or say so');
    await expect.element(page.getByTestId('agreement-version')).toHaveTextContent('Version 2, by Alex');
    await expect.element(page.getByTestId('agreement-acknowledged-count')).toHaveTextContent('1 of 2 acknowledged');
    await expect.element(page.getByTestId('agreement-member').first()).toHaveTextContent('Not yet');
    await expect.element(page.getByTestId('agreement-next-review')).toHaveTextContent('Mar 1, 2027');
  });

  it('acknowledges the version that is shown', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('agreement-acknowledge').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/agreement/acknowledge', {
      method: 'POST',
      body: { version: 2 },
    });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('shows the new version when it changed before it was acknowledged', async () => {
    const { xfetch, notifications } = setup(base, {}, 409);

    await page.getByTestId('agreement-acknowledge').click();

    await vi.waitFor(() => expect(notifications.warning).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/t1/agreement');
  });

  it('lets viewers read only', async () => {
    setup({ ...base, reviewDue: true }, { canWrite: false });

    await expect.element(page.getByTestId('agreement-review-due')).toBeVisible();
    for (const id of ['edit', 'acknowledge', 'review-done', 'review-due-done', 'cadence']) {
      expect(page.getByTestId(`agreement-${id}`).query()).toBeNull();
    }
  });

  it('starts from the starter set, as a first version', async () => {
    const { xfetch } = setup(none);

    await page.getByTestId('agreement-start-set').click();
    await expect.element(page.getByTestId('agreement-title').first()).toHaveValue('Meetings start and end on time');
    expect(page.getByTestId('agreement-row').elements()).toHaveLength(6);
    expect(page.getByTestId('agreement-note').query()).toBeNull();
    await page.getByTestId('agreement-save').click();

    const [url, options] = xfetch.mock.calls.at(-1)!;
    expect(url).toBe('/api/teams/t1/agreement');
    expect(options.method).toBe('PUT');
    expect(options.body.version).toBe(0);
    expect(options.body.items).toHaveLength(6);
    expect(options.body.items[0]).not.toHaveProperty('id');
  });

  it('adds, moves and removes agreements, keeping the IDs of those there', async () => {
    const { xfetch } = setup();

    await page.getByTestId('agreement-edit').click();
    await page.getByTestId('agreement-add').click();
    await expect.element(page.getByTestId('agreement-save')).toBeDisabled();
    await page.getByTestId('agreement-title').nth(2).fill('No meetings on Friday');
    await page.getByTestId('agreement-category').nth(2).selectOptions('meetings');
    await page.getByTestId('agreement-up').nth(2).click();
    await page.getByTestId('agreement-remove').first().click();
    await page.getByTestId('agreement-note').fill('Focus');
    await page.getByTestId('agreement-save').click();

    expect(xfetch.mock.calls.at(-1)![1].body).toEqual({
      version: 2,
      note: 'Focus',
      items: [{ title: 'No meetings on Friday', text: '', category: 'meetings' }, items[1]],
    });
    await expect.element(page.getByTestId('agreement-form')).not.toBeInTheDocument();
  });

  it('keeps what was written when someone else saved first', async () => {
    const { xfetch } = setup(base, {}, 409);

    await page.getByTestId('agreement-edit').click();
    await page.getByTestId('agreement-title').first().fill('Be early');
    await page.getByTestId('agreement-save').click();

    await expect.element(page.getByTestId('agreement-conflict')).toBeVisible();
    await expect.element(page.getByTestId('agreement-title').first()).toHaveValue('Be early');
    await expect.element(page.getByTestId('agreement-save')).toBeDisabled();

    // cancelling shows theirs
    await page.getByTestId('agreement-cancel').click();
    await expect.element(page.getByTestId('agreement-form')).not.toBeInTheDocument();
    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/t1/agreement');
  });

  it('lets team admins choose the cadence and the retro prompt', async () => {
    const { xfetch } = setup(base, { canManage: true });

    await page.getByTestId('agreement-cadence').selectOptions('12');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/agreement/settings', {
        method: 'PUT',
        body: { reviewMonths: 12, retroPrompt: false },
      }),
    );
    await page.getByText('Prompt for a review at the start of a retro').click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/agreement/settings', {
        method: 'PUT',
        body: { reviewMonths: 3, retroPrompt: true },
      }),
    );
  });

  it('marks a review that is due as done', async () => {
    const { xfetch } = setup({ ...base, reviewDue: true });

    await page.getByTestId('agreement-review-due-done').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/agreement/review', { method: 'POST' });
  });

  it('shows how the agreement changed', async () => {
    const { xfetch } = setup();

    await page.getByTestId('agreement-history-toggle').click();

    const version = page.getByTestId('agreement-version-2');
    await expect.element(version).toHaveTextContent('From the retro');
    await expect.element(version.getByTestId('agreement-change').first()).toHaveTextContent('Be there Be on time');
    await expect
      .element(version.getByTestId('agreement-change').nth(1))
      .toHaveTextContent('Removed No meetings on Friday');

    await page.getByTestId('agreement-history-more').click();
    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/t1/agreement/versions?limit=10&offset=1');
  });
});
