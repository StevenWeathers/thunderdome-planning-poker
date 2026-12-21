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

  it.each(['team', 'organization', 'department'])('resends a %s invite', async pageType => {
    const { xfetch } = setup(pageType);

    await page.getByRole('button', { name: 'Resend' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/invites/i1/resend', { method: 'POST' });
  });
});

describe('InvitesList without a subscription', () => {
  it('says why an invite can not be resent', async () => {
    const notifications = {
      show: vi.fn(),
      success: vi.fn(),
      danger: vi.fn(),
      warning: vi.fn(),
      info: vi.fn(),
      removeToast: vi.fn(),
    };
    const xfetch = vi.fn((_url: string, options?: { method?: string }) =>
      options?.method === 'POST'
        ? Promise.reject([
            new Error('forbidden'),
            new Response(JSON.stringify({ error: 'ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED' }), { status: 403 }),
          ])
        : Promise.resolve(new Response(JSON.stringify({ data: [invite] }))),
    );
    render(InvitesList, { xfetch, router: {}, notifications, pageType: 'project', teamPrefix: '/api/projects/p1' });

    await page.getByRole('button', { name: 'Resend' }).click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('needs a Team or Organization')),
    );
  });
});

describe('InvitesList when the email fails to send', () => {
  it('says the email will be tried again', async () => {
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
        new Response(
          JSON.stringify(
            options?.method === 'POST' ? { meta: { user_invited: true, email_queued: true } } : { data: [invite] },
          ),
        ),
      ),
    );
    render(InvitesList, { xfetch, router: {}, notifications, pageType: 'team', teamPrefix: '/api/teams/t1' });

    await page.getByRole('button', { name: 'Resend' }).click();

    await vi.waitFor(() => expect(notifications.warning).toHaveBeenCalledWith(expect.stringContaining('try again')));
    expect(notifications.success).not.toHaveBeenCalled();
  });
});
