import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import Invite from './Invite.svelte';

const respond = (data: unknown) => Promise.resolve(new Response(JSON.stringify({ data })));

function setup(inviteType: string, { verified = true, missing = false } = {}) {
  user.create({ id: 'u1', name: 'Invitee', rank: 'REGISTERED' } as any);

  const xfetch = vi.fn((endpoint: string, options?: { method?: string }) => {
    if (endpoint === '/api/users/u1') return respond({ verified });
    if (options?.method) return respond({ id: 'e1', name: 'Apollo' });
    if (missing) return Promise.reject([new Error('Not Found'), new Response('{}', { status: 404 })]);

    return respond({ inviteId: 'i1', inviteType, name: 'Apollo', role: 'MEMBER', expireDate: '2030-01-01T00:00:00Z' });
  });

  render(Invite, {
    xfetch,
    router: { route: vi.fn() },
    notifications: {
      show: vi.fn(),
      success: vi.fn(),
      danger: vi.fn(),
      warning: vi.fn(),
      info: vi.fn(),
      removeToast: vi.fn(),
    },
    inviteType,
    inviteId: 'i1',
  });

  return { xfetch };
}

describe('Invite', () => {
  it.each(['organization', 'department', 'team', 'project'])('joins the %s only once accepted', async inviteType => {
    const { xfetch } = setup(inviteType);

    await expect.element(page.getByText(`You have been invited to join`)).toBeVisible();
    await expect.element(page.getByText('Apollo')).toBeVisible();
    await expect.element(page.getByText('MEMBER')).toBeVisible();
    expect(xfetch).not.toHaveBeenCalledWith(`/api/users/u1/invite/${inviteType}/i1`, expect.anything());

    await page.getByRole('button', { name: 'Accept Invite' }).click();

    await expect.element(page.getByText(`You have successfully joined the ${inviteType}`)).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Continue' })).toBeVisible();
  });

  it('can reject the invite', async () => {
    const { xfetch } = setup('team');

    await page.getByRole('button', { name: 'Reject Invite' }).click();

    await expect.element(page.getByText('Invite rejected')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/invite/team/i1', { method: 'DELETE' });
  });

  it('does not offer rejecting to unverified users', async () => {
    setup('team', { verified: false });

    await expect.element(page.getByRole('button', { name: 'Accept Invite' })).toBeVisible();
    expect(page.getByRole('button', { name: 'Reject Invite' }).query()).toBeNull();
  });

  it('says when the invite is gone', async () => {
    setup('team', { missing: true });

    await expect.element(page.getByText('This invite no longer exists or has expired.')).toBeVisible();
  });
});
