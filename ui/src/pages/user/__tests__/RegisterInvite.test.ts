import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { AppConfig } from '../../../config';
import Register from '../Register.svelte';

const props = (invites: Record<string, string | undefined> = {}) => ({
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
  ...invites,
});

describe('registering with guests allowed', () => {
  beforeEach(() => {
    AppConfig.AllowRegistration = true;
    AppConfig.AllowGuests = true;
  });

  afterEach(() => {
    delete AppConfig.AllowGuests;
  });

  it('offers a guest account without an invite', async () => {
    render(Register, props());

    await expect.element(page.getByRole('button', { name: 'Register as Guest' })).toBeVisible();
    await expect.element(page.getByRole('checkbox')).toBeVisible();
  });

  it.each([
    ['team', { teamInviteId: 'i1' }],
    ['organization', { orgInviteId: 'i1' }],
    ['department', { deptInviteId: 'i1' }],
    ['project', { projectInviteId: 'i1' }],
  ])('only creates an account for a %s invite', async (_, invite) => {
    render(Register, props(invite));

    await expect.element(page.getByRole('button', { name: 'Create Account' })).toBeVisible();
    expect(page.getByRole('button', { name: 'Register as Guest' }).query()).toBeNull();
    expect(page.getByRole('checkbox').query()).toBeNull();
  });
});
