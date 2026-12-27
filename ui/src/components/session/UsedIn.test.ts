import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import UsedIn from './UsedIn.svelte';

const answer = (data: unknown) => vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data }) });
const notifications = { danger: vi.fn(), success: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;

describe('UsedIn', () => {
  it('links the sessions, naming the story of a game', async () => {
    const xfetch = answer([
      { type: 'retro', id: 'r', name: 'Sprint 1', path: '/retro/r' },
      { type: 'poker', id: 'g', name: 'Refine', storyId: 's', storyName: 'Sign in', path: '/battle/g' },
    ]);
    render(UsedIn, { kind: 'diagram', targetId: 'd1', xfetch, notifications });

    await expect.element(page.getByRole('link', { name: 'Sprint 1' })).toHaveAttribute('href', '/retro/r');
    await expect.element(page.getByRole('link', { name: 'Refine · Sign in' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/attachables/diagram/d1/sessions');
  });

  it('shows nothing when no session uses it', async () => {
    const xfetch = answer([]);
    render(UsedIn, { kind: 'wiki_page', targetId: 'p', xfetch, notifications });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('used-in').query()).toBeNull();
  });
});
