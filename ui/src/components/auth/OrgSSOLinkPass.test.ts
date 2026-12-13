import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { AppConfig } from '../../config';
import LoginForm from './LoginForm.svelte';
import OrgSSOLinkPass from './OrgSSOLinkPass.svelte';
import { linkPassOffered } from './orgSSO';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));
const refused = (status: number, error: string) =>
  Promise.reject([new Error(error), new Response(JSON.stringify({ error }), { status })]);

describe('linkPassOffered', () => {
  it('reads the link pass a refused sign in was given', async () => {
    expect(await linkPassOffered([new Error(), new Response('{"error":"SSO_LINK_REQUIRED"}', { status: 403 })])).toBe(
      'link',
    );
    expect(
      await linkPassOffered([new Error(), new Response('{"error":"SSO_LINK_MFA_REQUIRED"}', { status: 403 })]),
    ).toBe('mfa');
    expect(await linkPassOffered([new Error(), new Response('{"error":"SSO_REQUIRED"}', { status: 403 })])).toBe('');
    expect(await linkPassOffered([new Error(), new Response('{"error":"SSO_LINK_REQUIRED"}', { status: 401 })])).toBe(
      '',
    );
  });
});

describe('OrgSSOLinkPass', () => {
  it('starts linking at the identity provider', async () => {
    const xfetch = vi.fn(() => respond({ authorizeUrl: 'https://idp.example.org/auth' }));
    const navigate = vi.fn();
    render(OrgSSOLinkPass, { xfetch, notifications: notifications(), mfaRequired: false, onDone: vi.fn(), navigate });

    await userEvent.click(page.getByTestId('org-sso-link-pass-start'));

    await vi.waitFor(() => expect(navigate).toHaveBeenCalledWith('https://idp.example.org/auth'));
    expect(xfetch).toHaveBeenCalledWith('/api/auth/sso/link-pass/start', { method: 'POST', skip401Redirect: true });
  });

  it('asks for the two-factor code before linking', async () => {
    const xfetch = vi.fn(() => respond(null));
    render(OrgSSOLinkPass, { xfetch, notifications: notifications(), mfaRequired: true, onDone: vi.fn() });

    expect(page.getByTestId('org-sso-link-pass-start').query()).toBeNull();
    await userEvent.fill(page.getByLabelText('Authenticator Token'), '123456');
    await userEvent.keyboard('{Enter}');

    await expect.element(page.getByTestId('org-sso-link-pass-start')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/auth/sso/link-pass/mfa', {
      body: { passcode: '123456' },
      skip401Redirect: true,
    });
  });

  it('sends them back to sign in when the pass has expired', async () => {
    const notes = notifications();
    const onDone = vi.fn();
    render(OrgSSOLinkPass, {
      xfetch: vi.fn(() => refused(400, 'SSO_LINK_PASS_INVALID')),
      notifications: notes,
      mfaRequired: false,
      onDone,
    });

    await userEvent.click(page.getByTestId('org-sso-link-pass-start'));

    await vi.waitFor(() => expect(onDone).toHaveBeenCalled());
    expect(notes.danger).toHaveBeenCalledWith('That took too long. Sign in again to link your account.');
  });
});

describe('LoginForm with a link pass', () => {
  afterEach(() => {
    delete AppConfig.OrgSSOEnabled;
  });

  it('offers linking instead of a session when the password was right', async () => {
    AppConfig.OrgSSOEnabled = true;
    const router = { route: vi.fn() };
    render(LoginForm, {
      router,
      xfetch: vi.fn(() => refused(403, 'SSO_LINK_REQUIRED')),
      notifications: notifications(),
    });

    await userEvent.fill(page.getByTestId('username'), 'thor@example.org');
    await userEvent.fill(page.getByTestId('password'), 'correct horse battery');
    await userEvent.click(page.getByTestId('login'));

    await expect.element(page.getByTestId('org-sso-link-pass')).toBeInTheDocument();
    expect(page.getByTestId('password').query()).toBeNull();
    expect(router.route).not.toHaveBeenCalled();

    await userEvent.click(page.getByRole('button', { name: 'Back to sign in' }));
    await expect.element(page.getByTestId('password')).toHaveValue('');
  });
});
