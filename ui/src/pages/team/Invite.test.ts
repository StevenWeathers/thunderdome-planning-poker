import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import Invite from './Invite.svelte';

describe('Invite', () => {
  it.each(['organization', 'department', 'team', 'project'])('says which %s was joined', async inviteType => {
    user.create({ id: 'u1', name: 'Invitee', rank: 'REGISTERED' } as any);
    render(Invite, {
      xfetch: vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: { id: 'e1', name: 'Apollo' } })))),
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

    await expect.element(page.getByText(`You have successfully joined the ${inviteType}`)).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Continue' })).toBeVisible();
  });
});
