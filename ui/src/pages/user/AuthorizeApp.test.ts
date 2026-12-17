import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import AuthorizeApp from './AuthorizeApp.svelte';
import { takePendingAuthorization } from '../../components/auth/pendingAuthorization';
import { user } from '../../stores';

const requestId = '0b8f3b1c-6a2e-4d5f-9e7a-1c3b5d7f9a11';
const connectRequest = {
  clientName: 'Test App',
  clientHost: 'app.example.com',
  redirectUri: 'https://app.example.com/callback',
  redirectHost: 'app.example.com',
  blockedReason: '',
};

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));
const refused = (status: number) => Promise.reject([new Error('refused'), new Response('{}', { status })]);
const signIn = () => user.create({ id: 'u1', name: 'Thor', rank: 'REGISTERED' } as any);

const show = (xfetch: any, redirect = vi.fn(), router = { route: vi.fn() }) =>
  render(AuthorizeApp, { xfetch, redirect, router, notifications: notifications(), requestId });

describe('AuthorizeApp', () => {
  afterEach(() => {
    user.delete();
    localStorage.clear();
  });

  it('asks a signed out person to sign in, keeping the request to come back to', async () => {
    const xfetch = vi.fn();
    const router = { route: vi.fn() };
    show(xfetch, vi.fn(), router);

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith(`/login/authorize-app/${requestId}`, true));
    expect(xfetch).not.toHaveBeenCalled();
    expect(takePendingAuthorization()).toBe(requestId);
  });

  it('names the app and where it goes, and sends the person on when allowed', async () => {
    signIn();
    const xfetch = vi.fn((url: string) =>
      url.endsWith('/approve')
        ? respond({ redirectUrl: 'https://app.example.com/callback?code=abc' })
        : respond(connectRequest),
    );
    const redirect = vi.fn();
    show(xfetch, redirect);

    await expect.element(page.getByText('Test App wants to connect to your account')).toBeInTheDocument();
    await expect.element(page.getByTestId('authorize-app-redirect')).toHaveTextContent(connectRequest.redirectUri);

    await userEvent.click(page.getByTestId('authorize-app-approve'));

    await vi.waitFor(() => expect(redirect).toHaveBeenCalledWith('https://app.example.com/callback?code=abc'));
    expect(xfetch).toHaveBeenCalledWith(
      `/api/oauth-requests/${requestId}/approve`,
      expect.objectContaining({ method: 'POST' }),
    );
  });

  it('only lets a person who may not connect apps deny', async () => {
    signIn();
    const redirect = vi.fn();
    const xfetch = vi.fn((url: string) =>
      url.endsWith('/deny')
        ? respond({ redirectUrl: 'https://app.example.com/callback?error=access_denied' })
        : respond({ ...connectRequest, blockedReason: 'ADMIN_NOT_ALLOWED' }),
    );
    show(xfetch, redirect);

    await expect.element(page.getByRole('alert')).toHaveTextContent('Global admins');
    expect(page.getByTestId('authorize-app-approve').query()).toBeNull();

    await userEvent.click(page.getByTestId('authorize-app-deny'));

    await vi.waitFor(() =>
      expect(redirect).toHaveBeenCalledWith('https://app.example.com/callback?error=access_denied'),
    );
  });

  it('explains an expired request', async () => {
    signIn();
    show(vi.fn(() => refused(404)));

    await expect.element(page.getByTestId('authorize-app-error')).toHaveTextContent('invalid or has expired');
  });

  it('warns that nothing vouches for a self registered app returning to this device', async () => {
    signIn();
    show(
      vi.fn(() =>
        respond({
          ...connectRequest,
          clientHost: '',
          redirectUri: 'http://localhost:5000/oauth/callback',
          redirectHost: 'localhost:5000',
        }),
      ),
    );

    await expect.element(page.getByTestId('authorize-app-self-registered')).toBeInTheDocument();
    await expect.element(page.getByTestId('authorize-app-on-device')).toBeInTheDocument();
    expect(page.getByText('App details published by').query()).toBeNull();
  });

  it('has no such warnings for a published app returning to its site', async () => {
    signIn();
    show(vi.fn(() => respond(connectRequest)));

    await expect.element(page.getByText('App details published by')).toBeInTheDocument();
    expect(page.getByTestId('authorize-app-self-registered').query()).toBeNull();
    expect(page.getByTestId('authorize-app-on-device').query()).toBeNull();
  });
});
