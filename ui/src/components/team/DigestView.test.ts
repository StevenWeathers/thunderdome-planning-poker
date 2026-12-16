import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import DigestView from './DigestView.svelte';

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const none = { total: 0, items: [] };
const digest = {
  teamId: 't1',
  teamName: 'Platform',
  since: '2027-01-03T08:00:00Z',
  until: '2027-01-04T08:00:00Z',
  checkins: [
    {
      name: 'Ada',
      checkinDate: '2027-01-04',
      yesterday: 'Wrote the parser',
      today: 'Tests',
      blockers: 'Waiting on review',
      goalsMet: true,
    },
  ],
  checkinTotal: 1,
  goalsMetTotal: 1,
  blockerTotal: 1,
  itemsCompleted: {
    total: 12,
    items: [{ id: 'i1', key: 'PLAT-1', title: 'Ship it', projectId: 'p1', projectName: 'Platform', status: 'Done' }],
  },
  itemsStarted: none,
  itemsBlocked: none,
  itemsAdded: none,
};

describe('DigestView', () => {
  it('shows check-ins and the work that moved', async () => {
    const xfetch = vi.fn(() => respond(digest));
    render(DigestView, { xfetch, notifications: { danger: vi.fn() }, apiPrefix: '/api/teams/t1' } as any);

    await expect.element(page.getByText('Waiting on review')).toBeVisible();
    await expect
      .element(page.getByTestId('digest-checkin-summary'))
      .toHaveTextContent('1 check-ins, 1 with goals met, 1 with blockers');
    await expect.element(page.getByRole('link', { name: 'PLAT-1' })).toHaveAttribute('href', '/projects/p1/items/i1');
    await expect.element(page.getByText('11 more')).toBeVisible();
    // lists with nothing in them are left out
    expect(page.getByTestId('digest-started').query()).toBeNull();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/digest?period=daily');
  });

  it('renders check-in rich text as elements, not literal tags', async () => {
    const rich = {
      ...digest,
      checkins: [{ ...digest.checkins[0], yesterday: '<p>Finished the <strong>API</strong></p>' }],
    };
    const xfetch = vi.fn(() => respond(rich));
    render(DigestView, { xfetch, notifications: { danger: vi.fn() }, apiPrefix: '/api/teams/t1' } as any);

    const el = page.getByTestId('digest-checkin-yesterday');
    await expect.element(el).toBeVisible();
    expect(el.element().querySelector('p strong')?.textContent).toBe('API');
    expect(el.element().textContent).not.toContain('<p>');
  });

  it('shows a mention as a highlighted name', async () => {
    const rich = {
      ...digest,
      checkins: [{ ...digest.checkins[0], today: '<p>Pair with <span data-mention="u1">@Grace</span></p>' }],
    };
    const xfetch = vi.fn(() => respond(rich));
    render(DigestView, { xfetch, notifications: { danger: vi.fn() }, apiPrefix: '/api/teams/t1' } as any);

    const today = page.getByTestId('digest-checkin-today');
    await expect.element(page.getByTestId('digest-checkin-today')).toBeVisible();
    const span = today.element().querySelector('[data-mention="u1"]') as HTMLElement;
    expect(span.textContent).toBe('@Grace');
    expect(getComputedStyle(span).fontWeight).toBe('600');
  });

  it('says so when nothing happened', async () => {
    const empty = { ...digest, checkins: [], checkinTotal: 0, itemsCompleted: none };
    render(DigestView, {
      xfetch: vi.fn(() => respond(empty)),
      notifications: { danger: vi.fn() },
      apiPrefix: '/api/teams/t1',
    } as any);

    await expect.element(page.getByTestId('digest-empty')).toBeVisible();
  });

  it('looks back over a week when asked', async () => {
    const xfetch = vi.fn(() => respond(digest));
    render(DigestView, { xfetch, notifications: { danger: vi.fn() }, apiPrefix: '/api/teams/t1' } as any);

    await userEvent.click(page.getByRole('button', { name: 'Last week' }));

    await vi.waitFor(() => expect(xfetch).toHaveBeenLastCalledWith('/api/teams/t1/digest?period=weekly'));
  });

  it('reports a failure', async () => {
    const notifications = { danger: vi.fn() };
    render(DigestView, {
      xfetch: vi.fn(() => Promise.reject(new Error('nope'))),
      notifications,
      apiPrefix: '/api/teams/t1',
    } as any);

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to get the digest'));
  });
});
