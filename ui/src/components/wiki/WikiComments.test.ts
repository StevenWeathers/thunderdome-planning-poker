import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiComments from './WikiComments.svelte';
import { user } from '../../stores';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const comment = {
  id: 'c',
  user_id: 'other',
  user_name: 'Kim',
  avatar: '',
  gravatarHash: '',
  pictureUrl: '',
  comment: '<p>Ship it?</p>',
  created_date: '2026-12-01T10:00:00Z',
  updated_date: '2026-12-01T10:00:00Z',
  parent_id: null,
  reactions: [],
};

function setup(canWrite: boolean, isAdmin: boolean) {
  user.create({ id: 'me', name: 'Me', rank: 'REGISTERED' });
  const xfetch = vi.fn((path: string, options?: any) =>
    options ? ok(null) : ok(path.endsWith('/comments') ? [comment] : []),
  );
  render(WikiComments, {
    path: '/api/teams/1/wiki',
    pageId: 'p',
    canWrite,
    isAdmin,
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
  });
  return xfetch;
}

describe('wiki page comments', () => {
  it('are read by a viewer, who can change nothing', async () => {
    setup(false, false);

    await expect.element(page.getByRole('article', { name: /Kim/ })).toHaveTextContent('Ship it?');
    expect(page.getByTestId('comment-add').query()).toBeNull();
    expect(page.getByTestId('comment-reply').query()).toBeNull();
  });

  it('are deleted by an admin once confirmed, and read back', async () => {
    const xfetch = setup(true, true);

    await page.getByRole('button', { name: 'Delete', exact: true }).click();
    await page.getByRole('dialog').getByRole('button', { name: 'Delete', exact: true }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/comments/c', { method: 'DELETE' });
    await vi.waitFor(() => expect(xfetch.mock.calls.filter(call => call[0].endsWith('/comments'))).toHaveLength(2));
  });
});
