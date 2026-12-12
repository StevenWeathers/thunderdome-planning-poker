import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { get } from 'svelte/store';

import { AppConfig } from '../../../config';
import { user } from '../../../stores';
import VerifyAccount from '../VerifyAccount.svelte';

const signedIn = { id: 'u1', name: 'Thor', email: 'thor@example.com', rank: 'REGISTERED', verified: false };
const api = (verify: () => Promise<Response>) =>
  vi.fn((endpoint: string) =>
    endpoint === '/api/auth/verify'
      ? verify()
      : Promise.resolve(new Response(JSON.stringify({ data: { verified: true } }))),
  );

describe('VerifyAccount', () => {
  beforeEach(() => user.delete());
  afterEach(() => {
    delete AppConfig.RequireVerifiedEmail;
    user.delete();
  });

  it('verifies with the link and says so', async () => {
    const xfetch = api(() => Promise.resolve(new Response('{}')));
    render(VerifyAccount, { xfetch, verifyId: 'v1' });

    await expect.element(page.getByRole('alert')).toHaveTextContent('Account Verified');
    expect(xfetch).toHaveBeenCalledWith('/api/auth/verify', { body: { verifyId: 'v1' }, method: 'PATCH' });
    expect(page.getByTestId('verified-login-link').query()).toBeNull();
  });

  it('points them to sign in when the instance asks for verified emails', async () => {
    AppConfig.RequireVerifiedEmail = true;
    render(VerifyAccount, { xfetch: api(() => Promise.resolve(new Response('{}'))), verifyId: 'v1' });

    await expect.element(page.getByTestId('verified-login-link')).toBeInTheDocument();
  });

  it('clears the banner for the signed in user', async () => {
    AppConfig.RequireVerifiedEmail = true;
    user.create(signedIn as any);
    render(VerifyAccount, { xfetch: api(() => Promise.resolve(new Response('{}'))), verifyId: 'v1' });

    await vi.waitFor(() => expect(get(user).verified).toBe(true));
  });

  it('leaves the user alone when the link does not work', async () => {
    AppConfig.RequireVerifiedEmail = true;
    user.create(signedIn as any);
    const xfetch = api(() => Promise.reject([new Error('expired'), new Response('{}', { status: 400 })]));
    render(VerifyAccount, { xfetch, verifyId: 'v1' });

    await expect.element(page.getByRole('alert')).toHaveTextContent('Verification Failed');
    expect(xfetch).toHaveBeenCalledTimes(1);
    expect(get(user).verified).toBe(false);
    expect(page.getByTestId('verified-login-link').query()).toBeNull();
  });
});
