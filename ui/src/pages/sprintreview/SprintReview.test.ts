import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { flushSync } from 'svelte';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import SprintReview from './SprintReview.svelte';

const socket = vi.hoisted(() => ({
  onmessage: (_: { data: string }) => {},
  send: vi.fn(),
}));

vi.mock('../../lib/sockette', () => ({
  default: class {
    constructor(_: string, options: { onmessage: (e: { data: string }) => void }) {
      socket.onmessage = options.onmessage;
    }
    send = socket.send;
    close() {}
  },
}));

const item = (id: string, status: string) => ({
  id,
  itemKey: '',
  title: id,
  type: '',
  description: '',
  link: '',
  presenterId: '',
  presenterName: '',
  timeboxMinutes: 0,
  status,
});

// presents the item named, of the items given by their statuses
const setup = (currentItemId: string, statuses: Record<string, string>) => {
  render(SprintReview, {
    reviewId: 'review-1',
    notifications: { success: vi.fn(), danger: vi.fn(), warning: vi.fn() },
    router: { route: vi.fn() },
    xfetch: vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: [] }) })),
  } as any);
  socket.onmessage({
    data: JSON.stringify({
      type: 'init',
      value: JSON.stringify({
        id: 'review-1',
        name: 'Review',
        teamName: '',
        sprintName: '',
        sprintId: '',
        currentItemId,
        notes: '',
        users: [{ id: 'facilitator', name: 'facilitator', avatar: '', active: true }],
        facilitators: ['facilitator'],
        items: Object.entries(statuses).map(([id, status]) => item(id, status)),
        feedback: [],
        actions: [],
      }),
    }),
  });
  flushSync();
};

const sent = () =>
  socket.send.mock.calls.map(([e]) => {
    const { type, value } = JSON.parse(e);
    return [type, JSON.parse(value)];
  });

describe('SprintReview', () => {
  beforeEach(() => {
    user.create({ id: 'facilitator', name: 'facilitator', rank: 'REGISTERED' } as any);
    socket.send.mockClear();
  });

  afterEach(() => {
    user.delete();
  });

  it.each(['pending', 'skipped'])('skips the presented item, which was %s, and moves on', async status => {
    setup('a', { a: status, b: 'pending' });

    await page.getByRole('button', { name: 'Skipped', exact: true }).click();

    expect(sent()).toEqual([
      ['item_status', { itemId: 'a', status: 'skipped' }],
      ['current_item', { itemId: 'b' }],
    ]);
  });

  it.each([
    ['the next item still to be shown', 'b', { a: 'pending', b: 'pending', c: 'shown', d: 'pending' }, 'd'],
    ['an item passed over', 'b', { a: 'pending', b: 'pending', c: 'skipped' }, 'a'],
    ['the overall feedback after the last', 'b', { a: 'shown', b: 'pending' }, ''],
  ])('marks the presented item shown and moves on to %s', async (_, current, statuses, next) => {
    setup(current, statuses);

    await page.getByRole('button', { name: 'Mark as presented' }).click();

    expect(sent()).toEqual([
      ['item_status', { itemId: current, status: 'shown' }],
      ['current_item', { itemId: next }],
    ]);
  });
});
