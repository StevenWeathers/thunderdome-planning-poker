import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import Login from '../Login.svelte';
import Register from '../Register.svelte';

vi.mock('../../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../../config')>();

  return { ...config, AppConfig: { ...config.AppConfig, AllowRegistration: true } };
});

const inviteId = '6c4c4bf7-5c6f-4d3b-b1c9-9f9b4c8f5b11';

const props = () => ({
  xfetch: vi.fn(() =>
    Promise.resolve(new Response(JSON.stringify({ data: { email: 'invitee@thunderdome.dev' } }), { status: 200 })),
  ),
  notifications: {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  },
  router: { route: vi.fn() },
  battleId: null,
  retroId: null,
  storyboardId: null,
  orgInviteId: undefined,
  teamInviteId: undefined,
  deptInviteId: inviteId,
});

describe('department invites', () => {
  it('looks up the department invite when registering', async () => {
    const p = props();
    render(Register, p);

    await expect.element(page.getByText('to join your Department')).toBeVisible();
    expect(p.xfetch).toHaveBeenCalledWith(`/api/auth/invite/department/${inviteId}`);
  });

  it('keeps the invite on the register link from login', async () => {
    render(Login, props());

    await expect
      .element(page.getByRole('link', { name: 'Create Account' }))
      .toHaveAttribute('href', expect.stringContaining(`/register/department/${inviteId}`));
  });
});
