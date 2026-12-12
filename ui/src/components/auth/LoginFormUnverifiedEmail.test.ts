import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { AppConfig } from '../../config';
import LoginForm from './LoginForm.svelte';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const refused = (status: number, error: string) =>
  Promise.reject([new Error(error), new Response(JSON.stringify({ error }), { status })]);
const requestOptions = { publicKey: { challenge: 'Y2hhbGxlbmdl', rpId: 'localhost', userVerification: 'required' } };

async function signIn() {
  await userEvent.fill(page.getByTestId('username'), 'thor@example.com');
  await userEvent.fill(page.getByTestId('password'), 'correct horse battery');
  await userEvent.click(page.getByTestId('login'));
}

describe('LoginForm when the email is not verified', () => {
  afterEach(() => {
    delete AppConfig.PasskeyEnabled;
    vi.restoreAllMocks();
  });

  it('shows how to get a new link instead of a failed sign in', async () => {
    const xfetch = vi.fn(() => refused(403, 'EMAIL_NOT_VERIFIED'));
    const notes = notifications();
    const router = { route: vi.fn() };
    render(LoginForm, { router, xfetch, notifications: notes });

    await signIn();

    await expect.element(page.getByTestId('email-not-verified')).toBeInTheDocument();
    await expect.element(page.getByTestId('verify-resend-email')).toHaveValue('thor@example.com');
    expect(notes.danger).not.toHaveBeenCalled();
    expect(router.route).not.toHaveBeenCalled();
  });

  it('keeps the sign in form so they can try again once verified', async () => {
    const xfetch = vi.fn(() => refused(403, 'EMAIL_NOT_VERIFIED'));
    render(LoginForm, { router: { route: vi.fn() }, xfetch, notifications: notifications() });

    await signIn();

    await expect.element(page.getByTestId('email-not-verified')).toBeInTheDocument();
    await expect.element(page.getByTestId('password')).toBeInTheDocument();
  });

  it('sends the new link request from the notice', async () => {
    const xfetch = vi.fn((endpoint: string) =>
      endpoint === '/api/auth/verify/resend' ? Promise.resolve(new Response('{}')) : refused(403, 'EMAIL_NOT_VERIFIED'),
    );
    const notes = notifications();
    render(LoginForm, { router: { route: vi.fn() }, xfetch, notifications: notes });

    await signIn();
    await userEvent.click(page.getByTestId('verify-resend'));

    await vi.waitFor(() => expect(notes.success).toHaveBeenCalledTimes(1));
    expect(xfetch).toHaveBeenCalledWith(
      '/api/auth/verify/resend',
      expect.objectContaining({ body: { email: 'thor@example.com' } }),
    );
  });

  it.each([
    ['a wrong password', 401, 'INVALID_USER'],
    ['a disabled account', 403, 'USER_DISABLED'],
    ['a server error', 500, 'INTERNAL'],
  ])('shows the usual error for %s', async (_name, status, code) => {
    const xfetch = vi.fn(() => refused(status, code));
    const notes = notifications();
    render(LoginForm, { router: { route: vi.fn() }, xfetch, notifications: notes });

    await signIn();

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledTimes(1));
    expect(page.getByTestId('email-not-verified').query()).toBeNull();
  });

  it('drops the notice when they sign in again with the wrong password', async () => {
    let attempts = 0;
    const xfetch = vi.fn(() => (attempts++ === 0 ? refused(403, 'EMAIL_NOT_VERIFIED') : refused(401, 'INVALID_USER')));
    const notes = notifications();
    render(LoginForm, { router: { route: vi.fn() }, xfetch, notifications: notes });

    await signIn();
    await expect.element(page.getByTestId('email-not-verified')).toBeInTheDocument();
    await userEvent.click(page.getByTestId('login'));

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledTimes(1));
    expect(page.getByTestId('email-not-verified').query()).toBeNull();
  });

  it('shows it for a passkey that is refused too, and not for another failure', async () => {
    AppConfig.PasskeyEnabled = true;
    let finishWith = () => refused(403, 'EMAIL_NOT_VERIFIED');
    const xfetch = vi.fn((endpoint: string) =>
      endpoint === '/api/auth/passkey/login/begin'
        ? Promise.resolve(new Response(JSON.stringify({ data: { challengeId: 'c1', options: requestOptions } })))
        : finishWith(),
    );
    vi.spyOn(navigator.credentials, 'get').mockResolvedValue({ toJSON: () => ({ id: 'x' }) } as any);
    const notes = notifications();
    render(LoginForm, { router: { route: vi.fn() }, xfetch, notifications: notes });

    await userEvent.click(page.getByRole('button', { name: 'Sign in with a passkey' }));

    await expect.element(page.getByTestId('email-not-verified')).toBeInTheDocument();
    expect(notes.danger).not.toHaveBeenCalled();

    // the next attempt is refused for another reason
    finishWith = () => refused(401, 'INVALID_USER');
    await userEvent.click(page.getByRole('button', { name: 'Sign in with a passkey' }));

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledWith('Unable to sign in with that passkey'));
    expect(page.getByTestId('email-not-verified').query()).toBeNull();
  });
});
