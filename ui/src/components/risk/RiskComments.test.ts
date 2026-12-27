import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import RiskComments from './RiskComments.svelte';
import { user } from '../../stores';

const comment = (id: string, userId: string, text: string) => ({
  id,
  user_id: userId,
  user_name: userId === 'me' ? 'Sam' : 'Alex',
  avatar: '',
  gravatarHash: '',
  pictureUrl: '',
  comment: `<p>${text}</p>`,
  created_date: '2026-01-01T00:00:00Z',
  updated_date: '2026-01-01T00:00:00Z',
  parent_id: null,
  reactions: [],
});
const response = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('RiskComments', () => {
  const xfetch = vi.fn();
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };
  let found = { canComment: true, canModerate: false };

  beforeEach(() => {
    user.create({ id: 'me', name: 'Sam', rank: 'REGISTERED' } as never);
    found = { canComment: true, canModerate: false };
    xfetch.mockReset();
    xfetch.mockImplementation((url: string) =>
      url.endsWith('/risk-owners')
        ? response([])
        : response({ ...found, comments: [comment('c1', 'me', 'Mine'), comment('c2', 'them', 'Theirs')] }),
    );
  });

  const show = (readOnly = false) =>
    render(RiskComments, { xfetch, notifications, apiPrefix: '/api/teams/t1', riskId: 'r1', readOnly });

  it('shows the comments, with changing only your own', async () => {
    show();

    await expect.element(page.getByText('Theirs')).toBeInTheDocument();
    expect(page.getByRole('button', { name: 'Edit' }).elements()).toHaveLength(1);
    expect(page.getByRole('button', { name: 'Delete' }).elements()).toHaveLength(1);
    await expect.element(page.getByTestId('comment-add')).toBeInTheDocument();
  });

  it("lets admins delete others' comments, but not edit them", async () => {
    found.canModerate = true;
    show();

    await expect.element(page.getByText('Theirs')).toBeInTheDocument();
    expect(page.getByRole('button', { name: 'Edit' }).elements()).toHaveLength(1);
    expect(page.getByRole('button', { name: 'Delete' }).elements()).toHaveLength(2);
  });

  it.each([
    ['viewers', false, false],
    ['those reading what rolled up', true, true],
  ])('offers %s nothing to change', async (_, readOnly, canComment) => {
    found.canComment = canComment;
    show(readOnly);

    await expect.element(page.getByText('Theirs')).toBeInTheDocument();
    expect(page.getByTestId('comment-add').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Edit' }).query()).toBeNull();
  });
});
