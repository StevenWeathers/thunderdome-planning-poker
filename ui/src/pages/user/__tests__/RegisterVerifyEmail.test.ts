import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { AppConfig } from '../../../config';
import { user } from '../../../stores';
import Register from '../Register.svelte';

const registered = { id: 'u1', name: 'Thor', email: 'thor@example.com', rank: 'REGISTERED', verified: false };

async function register(xfetch: any, router = { route: vi.fn() }) {
  render(Register, {
    xfetch,
    router,
    notifications: { danger: vi.fn() } as any,
    battleId: null,
    retroId: null,
    storyboardId: null,
    orgInviteId: null,
    teamInviteId: null,
  });

  await userEvent.fill(page.getByPlaceholder('Enter your name'), 'Thor');
  await userEvent.fill(page.getByPlaceholder('Enter your email'), 'thor@example.com');
  await userEvent.fill(page.getByTestId('yourPassword1'), 'correct horse battery');
  await userEvent.fill(page.getByTestId('yourPassword2'), 'correct horse battery');
  await userEvent.click(page.getByRole('button', { name: 'Create Account' }));
}

describe('Register page when the email has to be verified', () => {
  afterEach(() => {
    delete AppConfig.RequireVerifiedEmail;
    delete AppConfig.AllowRegistration;
    user.delete();
    vi.restoreAllMocks();
  });

  it('asks them to check their email instead of signing them in', async () => {
    AppConfig.RequireVerifiedEmail = true;
    AppConfig.AllowRegistration = true;
    const create = vi.spyOn(user, 'create');
    const del = vi.spyOn(user, 'delete');
    const router = { route: vi.fn() };
    const xfetch = vi.fn().mockResolvedValue(new Response(JSON.stringify({ data: registered })));

    await register(xfetch, router);

    await expect.element(page.getByTestId('verify-email-sent')).toHaveTextContent('thor@example.com');
    expect(create).not.toHaveBeenCalled();
    expect(del).toHaveBeenCalled();
    expect(router.route).not.toHaveBeenCalled();
    await expect.element(page.getByRole('link', { name: 'Return to login' })).toBeInTheDocument();
  });

  it('forgets the guest they were, since the server ended that session', async () => {
    AppConfig.RequireVerifiedEmail = true;
    AppConfig.AllowRegistration = true;
    user.create({ id: 'g1', name: 'Guest', rank: 'GUEST' } as any);
    const xfetch = vi.fn().mockResolvedValue(new Response(JSON.stringify({ data: registered })));

    await register(xfetch);

    await expect.element(page.getByTestId('verify-email-sent')).toBeInTheDocument();
    let current: any;
    user.subscribe(u => (current = u))();
    expect(current.id).toBeUndefined();
  });

  it('signs them in as usual when the instance does not ask for it', async () => {
    AppConfig.AllowRegistration = true;
    const create = vi.spyOn(user, 'create');
    const router = { route: vi.fn() };
    const xfetch = vi
      .fn()
      .mockResolvedValue(new Response(JSON.stringify({ data: { ...registered, verified: false } })));

    await register(xfetch, router);

    await vi.waitFor(() => expect(router.route).toHaveBeenCalled());
    expect(create).toHaveBeenCalled();
    expect(page.getByTestId('verify-email-sent').query()).toBeNull();
  });
});
