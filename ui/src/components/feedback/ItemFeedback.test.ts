import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemFeedback from './ItemFeedback.svelte';

const notifications = () => ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() });
const summary = (data: any) => vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data }) }));

describe('ItemFeedback', () => {
  it('shows how much a work item was asked for', async () => {
    const xfetch = summary({ posts: 2, votes: 9, requesters: 7 });
    render(ItemFeedback, {
      xfetch: xfetch as any,
      notifications: notifications() as any,
      projectPrefix: '/api/projects/p1',
      itemId: 'i1',
    });

    await expect.element(page.getByTestId('item-feedback-votes')).toHaveTextContent('9');
    await expect.element(page.getByTestId('item-feedback-requesters')).toHaveTextContent('7');
    await expect.element(page.getByTestId('item-feedback-posts')).toHaveTextContent('2');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/feedback');
  });

  it('shows nothing for work nobody asked for', async () => {
    const xfetch = summary({ posts: 0, votes: 0, requesters: 0 });
    render(ItemFeedback, {
      xfetch: xfetch as any,
      notifications: notifications() as any,
      projectPrefix: '/api/projects/p1',
      itemId: 'i1',
    });

    await expect.poll(() => xfetch.mock.calls.length).toBe(1);
    expect(page.getByTestId('item-feedback').query()).toBeNull();
  });
});
