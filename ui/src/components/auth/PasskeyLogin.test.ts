import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { AppConfig } from '../../config';
import LoginForm from './LoginForm.svelte';

const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));
const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;

const requestOptions = { publicKey: { challenge: 'Y2hhbGxlbmdl', rpId: 'localhost', userVerification: 'required' } };
const loginData = {
  user: { id: 'u1', name: 'Thor', email: 'thor@example.com', rank: 'REGISTERED', theme: 'auto' },
  sessionId: 's1',
  mfaRequired: false,
  subscribed: false,
};

describe('passkey login', () => {
  afterEach(() => {
    delete AppConfig.PasskeyEnabled;
    localStorage.clear();
    vi.restoreAllMocks();
  });

  it('is not offered when disabled', async () => {
    render(LoginForm, { router: { route: vi.fn() } });

    await expect.element(page.getByTestId('password')).toBeInTheDocument();
    expect(page.getByTestId('use-passkey').query()).toBeNull();
  });

  it('logs in with the passkey and goes to the target page', async () => {
    (window as any).setTheme = vi.fn();
    AppConfig.PasskeyEnabled = true;
    const xfetch = vi.fn((endpoint: string) =>
      respond(
        endpoint === '/api/auth/passkey/login/begin' ? { challengeId: 'c1', options: requestOptions } : loginData,
      ),
    );
    const get = vi
      .spyOn(navigator.credentials, 'get')
      .mockResolvedValue({ toJSON: () => ({ id: 'credential-id' }) } as any);
    const router = { route: vi.fn() };
    render(LoginForm, { router, xfetch, targetPage: '/game/1' });

    await userEvent.click(page.getByRole('button', { name: 'Sign in with a passkey' }));

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/game/1', true));
    expect(get).toHaveBeenCalled();
    expect(xfetch).toHaveBeenCalledWith(
      '/api/auth/passkey/login/finish',
      expect.objectContaining({ body: { challengeId: 'c1', credential: { id: 'credential-id' } } }),
    );
  });

  it('is not an error to dismiss the browser prompt', async () => {
    AppConfig.PasskeyEnabled = true;
    const xfetch = vi.fn(() => respond({ challengeId: 'c1', options: requestOptions }));
    vi.spyOn(navigator.credentials, 'get').mockRejectedValue(new DOMException('cancelled', 'NotAllowedError'));
    const notes = notifications();
    const router = { route: vi.fn() };
    render(LoginForm, { router, xfetch, notifications: notes });

    await userEvent.click(page.getByRole('button', { name: 'Sign in with a passkey' }));

    await expect.element(page.getByRole('button', { name: 'Sign in with a passkey' })).toBeEnabled();
    expect(notes.danger).not.toHaveBeenCalled();
    expect(router.route).not.toHaveBeenCalled();
  });

  it('says when the server refuses the passkey', async () => {
    AppConfig.PasskeyEnabled = true;
    const xfetch = vi.fn((endpoint: string) =>
      endpoint === '/api/auth/passkey/login/begin'
        ? respond({ challengeId: 'c1', options: requestOptions })
        : Promise.reject([new Error('Unauthorized'), new Response('{}', { status: 401 })]),
    );
    vi.spyOn(navigator.credentials, 'get').mockResolvedValue({ toJSON: () => ({ id: 'x' }) } as any);
    const notes = notifications();
    const router = { route: vi.fn() };
    render(LoginForm, { router, xfetch, notifications: notes });

    await userEvent.click(page.getByRole('button', { name: 'Sign in with a passkey' }));

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledWith('Unable to sign in with that passkey'));
    expect(router.route).not.toHaveBeenCalled();
  });
});
