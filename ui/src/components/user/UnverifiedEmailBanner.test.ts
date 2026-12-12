import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { AppConfig } from '../../config';
import { user } from '../../stores';
import UnverifiedEmailBanner from './UnverifiedEmailBanner.svelte';

import type { SessionUser } from '../../types/user';

const registered = (overrides: Partial<SessionUser> = {}) =>
  ({
    id: 'u1',
    name: 'Thor',
    email: 'thor@example.com',
    rank: 'REGISTERED',
    verified: false,
    ...overrides,
  }) as SessionUser;
const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
// the server's answer to the one check of whether the cookie is out of date
const stillUnverified = () =>
  vi.fn((endpoint: string) =>
    Promise.resolve(new Response(JSON.stringify({ data: { verified: endpoint === '/api/users/u1' ? false : true } }))),
  );

describe('UnverifiedEmailBanner', () => {
  beforeEach(() => user.delete());
  afterEach(() => {
    delete AppConfig.RequireVerifiedEmail;
    user.delete();
  });

  it('is shown to a registered user who has not verified when the instance asks for it', async () => {
    AppConfig.RequireVerifiedEmail = true;
    user.create(registered());
    render(UnverifiedEmailBanner, { xfetch: stillUnverified(), notifications: notifications() });

    await expect.element(page.getByTestId('unverified-email-banner')).toBeInTheDocument();
  });

  it('is not shown when the instance does not ask for it', async () => {
    user.create(registered());
    const xfetch = stillUnverified();
    render(UnverifiedEmailBanner, { xfetch, notifications: notifications() });

    expect(page.getByTestId('unverified-email-banner').query()).toBeNull();
    expect(xfetch).not.toHaveBeenCalled();
  });

  it('is not shown to a user who has verified', async () => {
    AppConfig.RequireVerifiedEmail = true;
    user.create(registered({ verified: true }));
    render(UnverifiedEmailBanner, { xfetch: stillUnverified(), notifications: notifications() });

    expect(page.getByTestId('unverified-email-banner').query()).toBeNull();
  });

  it.each(['GUEST', 'PRIVATE'])('is not shown to a %s', async rank => {
    AppConfig.RequireVerifiedEmail = true;
    user.create(registered({ rank } as any));
    render(UnverifiedEmailBanner, { xfetch: stillUnverified(), notifications: notifications() });

    expect(page.getByTestId('unverified-email-banner').query()).toBeNull();
  });

  it('is not shown when signed out', async () => {
    AppConfig.RequireVerifiedEmail = true;
    render(UnverifiedEmailBanner, { xfetch: stillUnverified(), notifications: notifications() });

    expect(page.getByTestId('unverified-email-banner').query()).toBeNull();
  });

  it('is not shown when verified is not known', async () => {
    AppConfig.RequireVerifiedEmail = true;
    const { verified, ...unknown } = registered();
    user.create(unknown as SessionUser);
    render(UnverifiedEmailBanner, { xfetch: stillUnverified(), notifications: notifications() });

    expect(page.getByTestId('unverified-email-banner').query()).toBeNull();
  });

  it('checks once that the cookie is not out of date, and goes away when they have verified elsewhere', async () => {
    AppConfig.RequireVerifiedEmail = true;
    user.create(registered());
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: { verified: true } }))));
    render(UnverifiedEmailBanner, { xfetch, notifications: notifications() });

    await vi.waitFor(() => expect(page.getByTestId('unverified-email-banner').query()).toBeNull());
    expect(xfetch).toHaveBeenCalledTimes(1);
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1');
  });

  it('does not check again every time it is shown', async () => {
    AppConfig.RequireVerifiedEmail = true;
    user.create(registered());
    const xfetch = stillUnverified();
    render(UnverifiedEmailBanner, { xfetch, notifications: notifications() });

    await expect.element(page.getByTestId('unverified-email-banner')).toBeInTheDocument();
    user.update(registered({ name: 'Thor Odinson' }));
    await expect.element(page.getByTestId('unverified-email-banner')).toBeInTheDocument();

    expect(xfetch).toHaveBeenCalledTimes(1);
  });

  it('asks for the email again and says it was sent', async () => {
    AppConfig.RequireVerifiedEmail = true;
    user.create(registered());
    const xfetch = stillUnverified();
    const notes = notifications();
    render(UnverifiedEmailBanner, { xfetch, notifications: notes });

    await userEvent.click(page.getByTestId('unverified-email-resend'));

    await vi.waitFor(() => expect(notes.success).toHaveBeenCalledTimes(1));
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/request-verify', { method: 'POST' });
  });

  it('says so when the email could not be sent', async () => {
    AppConfig.RequireVerifiedEmail = true;
    user.create(registered());
    const xfetch = vi.fn((endpoint: string) =>
      endpoint === '/api/users/u1'
        ? Promise.resolve(new Response(JSON.stringify({ data: { verified: false } })))
        : Promise.reject([new Error('boom'), new Response('{}', { status: 500 })]),
    );
    const notes = notifications();
    render(UnverifiedEmailBanner, { xfetch, notifications: notes });

    await userEvent.click(page.getByTestId('unverified-email-resend'));

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledTimes(1));
    expect(notes.success).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('unverified-email-resend')).toBeEnabled();
  });
});
