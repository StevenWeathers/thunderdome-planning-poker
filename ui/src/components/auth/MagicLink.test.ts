import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { AppConfig } from '../../config';
import LoginForm from './LoginForm.svelte';
import MagicLinkPage from '../../pages/user/MagicLink.svelte';
import { saveTargetPage, takeTargetPage } from './magicLinkTarget';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;

const sentMessage = 'If an account with that email exists, a login link will be sent.';

describe('magic link login', () => {
  afterEach(() => {
    delete AppConfig.MagicLinkEnabled;
    delete AppConfig.MagicLinkRequired;
    localStorage.clear();
  });

  it('is not offered when disabled', async () => {
    render(LoginForm, { router: { route: vi.fn() } });

    await expect.element(page.getByTestId('password')).toBeInTheDocument();
    expect(page.getByRole('button', { name: 'Email me a login link' }).query()).toBeNull();
  });

  it('can be chosen instead of a password when optional', async () => {
    AppConfig.MagicLinkEnabled = true;
    const xfetch = vi.fn().mockResolvedValue(new Response());
    render(LoginForm, { router: { route: vi.fn() }, xfetch, targetPage: '/game/1' });

    await userEvent.fill(page.getByTestId('username'), 'thor@example.com');
    await userEvent.click(page.getByTestId('use-magic-link'));
    await expect.element(page.getByTestId('magic-link-email')).toHaveValue('thor@example.com');
    await userEvent.click(page.getByRole('button', { name: 'Email me a login link' }));

    await expect.element(page.getByRole('status')).toHaveTextContent(sentMessage);
    expect(xfetch).toHaveBeenCalledWith(
      '/api/auth/magic-link',
      expect.objectContaining({
        body: { email: 'thor@example.com' },
      }),
    );
    expect(takeTargetPage('', '/dashboard')).toBe('/game/1');
  });

  it('replaces password login when required', async () => {
    AppConfig.MagicLinkEnabled = true;
    AppConfig.MagicLinkRequired = true;
    render(LoginForm, { router: { route: vi.fn() } });

    await expect.element(page.getByTestId('magic-link-email')).toBeInTheDocument();
    expect(page.getByTestId('password').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Return to Login' }).query()).toBeNull();
  });

  it('only logs in once the button is clicked, then continues to the saved page', async () => {
    saveTargetPage('/game/1');
    (window as any).setTheme = vi.fn();
    const router = { route: vi.fn() };
    const xfetch = vi
      .fn()
      .mockResolvedValue(
        new Response(JSON.stringify({ data: { user: { id: 'u1', theme: 'auto' }, mfaRequired: false } })),
      );
    render(MagicLinkPage, { xfetch, router, notifications: notifications(), token: 'abc' });

    await expect.element(page.getByTestId('magic-link-login')).toBeInTheDocument();
    expect(xfetch).not.toHaveBeenCalled();
    await userEvent.click(page.getByTestId('magic-link-login'));

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/game/1', true));
    expect(xfetch).toHaveBeenCalledWith(
      '/api/auth/magic-link/login',
      expect.objectContaining({
        body: { token: 'abc' },
      }),
    );
  });

  it('asks for the authenticator code when MFA is enabled', async () => {
    const router = { route: vi.fn() };
    const xfetch = vi
      .fn()
      .mockResolvedValue(
        new Response(JSON.stringify({ data: { user: { id: 'u1' }, mfaRequired: true, sessionId: 's1' } })),
      );
    render(MagicLinkPage, { xfetch, router, notifications: notifications(), token: 'abc' });

    await userEvent.click(page.getByTestId('magic-link-login'));

    await expect.element(page.getByPlaceholder('Enter code')).toBeInTheDocument();
    expect(router.route).not.toHaveBeenCalled();
  });

  it('explains an invalid or expired link', async () => {
    const xfetch = vi.fn().mockRejectedValue([new Error(), { status: 401 }]);
    render(MagicLinkPage, { xfetch, router: { route: vi.fn() }, notifications: notifications(), token: 'old' });

    await userEvent.click(page.getByTestId('magic-link-login'));

    await expect.element(page.getByRole('alert')).toHaveTextContent('invalid or has expired');
  });

  it('ignores a saved page outside the app', () => {
    saveTargetPage('//evil.example.com');
    expect(takeTargetPage('', '/dashboard')).toBe('/dashboard');
    saveTargetPage('https://evil.example.com');
    expect(takeTargetPage('', '/dashboard')).toBe('/dashboard');
  });
});
