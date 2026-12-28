import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { flushSync } from 'svelte';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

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
  const review = {
    id: 'review-1',
    name: 'Review',
    teamName: '',
    sprintName: '',
    sprintId: '',
    notes: '',
    users: [{ id: 'facilitator', name: 'facilitator', avatar: '', active: true }],
    facilitators: ['facilitator'],
    items: Object.entries(statuses).map(([id, status]) => item(id, status)),
    feedback: [],
    actions: [],
  };
  const receive = (type: string, current: string) => {
    socket.onmessage({
      data: JSON.stringify({ type, value: JSON.stringify({ ...review, currentItemId: current }) }),
    });
    flushSync();
  };
  receive('init', currentItemId);

  return (current: string) => receive('review_updated', current);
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

  // the editor is only loaded once a comment is started
  const startTyping = async () => {
    await page.getByRole('button', { name: 'Write a comment...' }).click();
    await expect.element(page.getByRole('textbox', { name: 'Comment' })).toBeVisible();
    await userEvent.keyboard('half a thought');
    await expect.element(page.getByText('half a thought')).toBeVisible();
  };

  it.each([
    ['another item', 'b', /^b /],
    ['the whole review', '', /^Feedback on the whole review/],
  ])('keeps someone writing on their item when %s is presented', async (_, next, entry) => {
    const present = setup('a', { a: 'pending', b: 'pending' });
    await startTyping();

    present(next);

    await expect.element(page.getByText('half a thought')).toBeVisible();
    await expect.element(page.getByRole('button', { name: entry })).toHaveTextContent('Presenting now');
    await page.getByRole('button', { name: entry }).click();
    await expect.element(page.getByText('half a thought')).not.toBeVisible();
  });

  it('moves someone who is not writing', async () => {
    const present = setup('a', { a: 'pending', b: 'pending' });

    present('b');

    await expect.element(page.getByRole('heading', { level: 2, name: 'b' })).toBeVisible();
  });

  it('keeps what is being typed on the whole review while items are looked at', async () => {
    setup('a', { a: 'pending', b: 'pending' });
    await page.getByRole('button', { name: 'Feedback on the whole review' }).click();
    await startTyping();

    await page.getByRole('button', { name: /^b / }).click();
    await expect.element(page.getByText('half a thought')).not.toBeVisible();
    await page.getByRole('button', { name: 'Feedback on the whole review' }).click();

    await expect.element(page.getByText('half a thought')).toBeVisible();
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
