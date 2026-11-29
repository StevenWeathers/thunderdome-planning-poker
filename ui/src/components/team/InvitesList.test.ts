import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import InvitesList from './InvitesList.svelte';

const invite = {
  invite_id: 'i1',
  email: 'late@thunderdome.dev',
  role: 'MEMBER',
  created_date: '2026-01-01T00:00:00Z',
  expire_date: '2026-01-02T00:00:00Z',
  expired: true,
};

function setup(pageType: string) {
  const notifications = {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  };
  const xfetch = vi.fn((_url: string, options?: { method?: string }) =>
    Promise.resolve(
      new Response(JSON.stringify(options?.method === 'POST' ? { meta: { user_invited: true } } : { data: [invite] })),
    ),
  );
  render(InvitesList, { xfetch, router: {}, notifications, pageType, teamPrefix: '/api/projects/p1' });

  return { xfetch, notifications };
}

describe('InvitesList', () => {
  it('marks an expired project invite and resends it', async () => {
    const { xfetch, notifications } = setup('project');

    await expect.element(page.getByTestId('invite-expired')).toBeVisible();
    await page.getByRole('button', { name: 'Resend' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/invites/i1/resend', { method: 'POST' });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('offers no resend for other invites', async () => {
    setup('team');

    await expect.element(page.getByTestId('invite-user-email')).toBeVisible();
    expect(page.getByRole('button', { name: 'Resend' }).query()).toBeNull();
  });
});
