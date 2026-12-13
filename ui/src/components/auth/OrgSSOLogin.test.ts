import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { AppConfig } from '../../config';
import LoginForm from './LoginForm.svelte';
import OrgSSOLogin from './OrgSSOLogin.svelte';
import { isSSORequired, loginOutcome } from './orgSSO';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;
const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));
const refused = (status: number, error: string) =>
  Promise.reject([new Error(error), new Response(JSON.stringify({ error }), { status })]);

describe('OrgSSOLogin', () => {
  it('sends the browser to the organization SSO the email routes to', async () => {
    const xfetch = vi.fn(() => respond({ sso: true, required: false, loginUrl: '/oauth/org/o1/login' }));
    const navigate = vi.fn();
    render(OrgSSOLogin, { xfetch, notifications: notifications(), navigate });

    await userEvent.click(page.getByTestId('use-org-sso'));
    await userEvent.fill(page.getByTestId('org-sso-email'), 'thor@example.org');
    await userEvent.click(page.getByTestId('org-sso-continue'));

    await vi.waitFor(() => expect(navigate).toHaveBeenCalledWith('/oauth/org/o1/login'));
    expect(xfetch).toHaveBeenCalledWith(
      '/api/auth/sso/discover',
      expect.objectContaining({ body: { email: 'thor@example.org' } }),
    );
  });

  it('says so when no organization SSO is set up for the email', async () => {
    const xfetch = vi.fn(() => respond({ sso: false, required: false, loginUrl: '' }));
    const navigate = vi.fn();
    render(OrgSSOLogin, { xfetch, notifications: notifications(), navigate });

    await userEvent.click(page.getByTestId('use-org-sso'));
    await userEvent.fill(page.getByTestId('org-sso-email'), 'thor@example.org');
    await userEvent.click(page.getByTestId('org-sso-continue'));

    await expect.element(page.getByText('No organization SSO is set up for this email.')).toBeInTheDocument();
    expect(navigate).not.toHaveBeenCalled();
  });

  it('opens with the email when SSO is required', async () => {
    render(OrgSSOLogin, {
      xfetch: vi.fn(),
      notifications: notifications(),
      initialEmail: 'thor@example.org',
      required: true,
    });

    await expect.element(page.getByTestId('org-sso-required')).toBeInTheDocument();
    await expect.element(page.getByTestId('org-sso-email')).toHaveValue('thor@example.org');
  });
});

describe('LoginForm with organization SSO', () => {
  afterEach(() => {
    delete AppConfig.OrgSSOEnabled;
  });

  it('offers organization SSO when it is on', async () => {
    AppConfig.OrgSSOEnabled = true;
    render(LoginForm, { router: { route: vi.fn() }, xfetch: vi.fn(), notifications: notifications() });

    await expect.element(page.getByTestId('use-org-sso')).toBeInTheDocument();
  });

  it('offers nothing when it is off', async () => {
    render(LoginForm, { router: { route: vi.fn() }, xfetch: vi.fn(), notifications: notifications() });

    await expect.element(page.getByTestId('login')).toBeInTheDocument();
    expect(page.getByTestId('use-org-sso').query()).toBeNull();
  });

  it('points a password sign in that SSO is required for to the SSO', async () => {
    AppConfig.OrgSSOEnabled = true;
    const notes = notifications();
    const router = { route: vi.fn() };
    render(LoginForm, { router, xfetch: vi.fn(() => refused(403, 'SSO_REQUIRED')), notifications: notes });

    await userEvent.fill(page.getByTestId('username'), 'thor@example.org');
    await userEvent.fill(page.getByTestId('password'), 'correct horse battery');
    await userEvent.click(page.getByTestId('login'));

    await expect.element(page.getByTestId('org-sso-required')).toBeInTheDocument();
    await expect.element(page.getByTestId('org-sso-email')).toHaveValue('thor@example.org');
    expect(notes.danger).not.toHaveBeenCalled();
    expect(router.route).not.toHaveBeenCalled();
  });
});

describe('orgSSO helpers', () => {
  it('reads only the SSO_REQUIRED refusal, leaving the response readable', async () => {
    const response = new Response(JSON.stringify({ error: 'SSO_REQUIRED' }), { status: 403 });
    expect(await isSSORequired([new Error(), response])).toBe(true);
    expect((await response.json()).error).toBe('SSO_REQUIRED');

    const other = new Response(JSON.stringify({ error: 'EMAIL_NOT_VERIFIED' }), { status: 403 });
    expect(await isSSORequired([new Error(), other])).toBe(false);
    expect(await isSSORequired(undefined)).toBe(false);
  });

  it.each([
    ['?ssoError=failed', 'failed'],
    ['?ssoError=account_exists', 'account_exists'],
    ['?ssoError=required', 'required'],
    ['?sso=confirm', 'confirm'],
    ['?ssoError=<script>', ''],
    ['', ''],
  ])('reads the outcome of %s', (search, want) => {
    expect(loginOutcome(search)).toBe(want);
  });
});
