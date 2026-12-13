import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { get } from 'svelte/store';

import OrgSSOConfirm from './OrgSSOConfirm.svelte';
import { user } from '../../stores';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));
const refused = (status: number, error: string) =>
  Promise.reject([new Error(error), new Response(JSON.stringify({ error }), { status })]);

describe('OrgSSOConfirm', () => {
  afterEach(() => user.delete());

  it('waits for a click before using the token, then signs in', async () => {
    (window as any).setTheme = vi.fn();
    const xfetch = vi.fn(() =>
      respond({
        purpose: 'login',
        user: { id: 'u1', name: 'Thor', email: 'thor@example.org', rank: 'REGISTERED', theme: 'auto' },
        subscribed: false,
      }),
    );
    const router = { route: vi.fn() };
    render(OrgSSOConfirm, { xfetch, router, notifications: notifications(), token: 't1' });

    await expect.element(page.getByTestId('org-sso-confirm')).toBeInTheDocument();
    expect(xfetch).not.toHaveBeenCalled();

    await userEvent.click(page.getByTestId('org-sso-confirm'));

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/dashboard', true));
    expect(xfetch).toHaveBeenCalledWith('/api/auth/sso/confirm', expect.objectContaining({ body: { token: 't1' } }));
    expect(get(user).id).toBe('u1');
  });

  it('returns a link to the profile', async () => {
    const notes = notifications();
    const router = { route: vi.fn() };
    render(OrgSSOConfirm, {
      xfetch: vi.fn(() => respond({ purpose: 'link' })),
      router,
      notifications: notes,
      token: 't1',
    });

    await userEvent.click(page.getByTestId('org-sso-confirm'));

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/profile?tab=connections', true));
    expect(notes.success).toHaveBeenCalled();
  });

  it.each([
    [400, 'ORG_SSO_CONFIRMATION_INVALID', 'This link is invalid'],
    [409, 'SSO_ACCOUNT_EXISTS', 'An account with this email already exists'],
    [403, 'SSO_LOGIN_FAILED', 'SSO sign in failed'],
  ])('explains a %s refusal', async (status, code, text) => {
    render(OrgSSOConfirm, {
      xfetch: vi.fn(() => refused(status, code)),
      router: { route: vi.fn() },
      notifications: notifications(),
      token: 't1',
    });

    await userEvent.click(page.getByTestId('org-sso-confirm'));

    await expect.element(page.getByTestId('org-sso-confirm-error')).toHaveTextContent(text);
  });
});
