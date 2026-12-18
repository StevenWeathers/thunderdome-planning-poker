import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import OneOnOneList from './OneOnOneList.svelte';
import OneOnOneMeetings from './OneOnOneMeetings.svelte';
import { user } from '../../stores';

const summary = {
  id: 'm1',
  organizationId: 'o1',
  organizationName: 'Acme',
  otherId: 'u2',
  otherName: 'Dana',
  frequency: 'weekly',
  requested: false,
  requestedByMe: false,
  canWrite: true,
  nextDate: '2027-01-04',
};
const item = {
  id: 'i1',
  kind: 'topic',
  content: 'Holiday',
  authorId: 'u2',
  assigneeId: '',
  done: false,
  refType: '',
  refTitle: '',
};
const detail = (changes = {}) => ({
  ...summary,
  meetings: [{ id: 'mt1', date: '2027-01-04', closed: false, note: 'just for me', items: [item] }],
  ...changes,
});

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const notifications = { success: vi.fn(), danger: vi.fn() } as any;

function api(responses: Record<string, unknown>) {
  return vi.fn((url: string, options?: { method?: string }) =>
    answer(options?.method ? detail() : (responses[url] ?? [])),
  ) as any;
}

describe('1:1s', () => {
  beforeEach(() => user.create({ id: 'u1', name: 'Me', rank: 'REGISTERED' }));

  it('lets a request be accepted by the one asked', async () => {
    const xfetch = api({
      '/api/one-on-ones': [{ ...summary, requested: true, canWrite: false }],
      '/api/one-on-one-organizations': [{ id: 'o1', name: 'Acme', canWrite: true }],
    });
    render(OneOnOneList, { xfetch, notifications, open: vi.fn() });

    await page.getByRole('button', { name: 'Accept' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/one-on-ones/m1/accept', { method: 'POST' });
  });

  it('adds a topic and saves the private note', async () => {
    const xfetch = api({ '/api/one-on-ones/m1': detail() });
    render(OneOnOneMeetings, { xfetch, notifications, oneOnOneId: 'm1' });

    await expect.element(page.getByLabelText('My private note')).toHaveValue('just for me');
    await page.getByLabelText('New topic').fill('Training');
    await page.getByRole('button', { name: 'Add topic' }).click();
    await page.getByRole('button', { name: 'Save note' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/one-on-ones/m1/meetings/mt1/items', {
      method: 'POST',
      body: { kind: 'topic', content: 'Training', refType: '', refId: '' },
    });
    expect(xfetch).toHaveBeenCalledWith('/api/one-on-ones/m1/meetings/mt1/note', {
      method: 'PUT',
      body: { content: 'just for me' },
    });
    // another person's topic is not the reader's to remove
    expect(page.getByRole('button', { name: 'Delete Holiday' }).query()).toBeNull();
  });

  it('only reads once the 1:1 has ended', async () => {
    const xfetch = api({ '/api/one-on-ones/m1': detail({ canWrite: false }) });
    render(OneOnOneMeetings, { xfetch, notifications, oneOnOneId: 'm1' });

    await expect.element(page.getByText('Holiday')).toBeVisible();
    await expect.element(page.getByLabelText('My private note')).toHaveAttribute('readonly');
    expect(page.getByRole('button', { name: 'Add topic' }).query()).toBeNull();
    expect(page.getByRole('button', { name: 'Held' }).query()).toBeNull();
  });

  it('asks before deleting an item', async () => {
    const xfetch = api({
      '/api/one-on-ones/m1': detail({
        meetings: [{ id: 'mt1', date: '2027-01-04', closed: false, note: '', items: [{ ...item, authorId: 'u1' }] }],
      }),
    });
    render(OneOnOneMeetings, { xfetch, notifications, oneOnOneId: 'm1' });

    await page.getByRole('button', { name: 'Delete Holiday' }).click();
    expect(xfetch).not.toHaveBeenCalledWith('/api/one-on-ones/m1/meetings/mt1/items/i1', expect.anything());
    await page.getByRole('button', { name: 'Delete', exact: true }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/one-on-ones/m1/meetings/mt1/items/i1', {
      method: 'DELETE',
      body: undefined,
    });
  });
});
