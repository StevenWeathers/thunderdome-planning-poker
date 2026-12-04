import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import SetupMFA from './SetupMFA.svelte';

const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));
const notifications = () => ({ success: vi.fn(), danger: vi.fn() }) as any;
const refused = (error: string, status = 403) =>
  Promise.reject([new Error('no'), new Response(JSON.stringify({ error }), { status })]);

function setup(validate: () => Promise<any>) {
  const xfetch = vi.fn((endpoint: string) =>
    endpoint === '/api/auth/mfa/setup/generate' ? respond({ qrCode: 'AAAA', secret: 'SECRET' }) : validate(),
  );
  const notes = notifications();
  const handleComplete = vi.fn();
  render(SetupMFA, { xfetch, notifications: notes, handleComplete } as any);
  return { xfetch, notes, handleComplete };
}

describe('SetupMFA', () => {
  it('sends the password with the code, and finishes', async () => {
    const { xfetch, notes, handleComplete } = setup(() => respond({ result: 'SUCCESS' }));

    const submit = page.getByRole('button', { name: 'Confirm Token' });
    await userEvent.fill(page.getByLabelText('Authenticator Token'), '123456');
    await expect.element(submit).toBeDisabled();
    await userEvent.fill(page.getByLabelText('Your password'), 'hunter2');
    await userEvent.click(submit);

    await vi.waitFor(() => expect(handleComplete).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/auth/mfa/setup/validate', {
      body: { secret: 'SECRET', passcode: '123456', password: 'hunter2' },
    });
    expect(notes.success).toHaveBeenCalledWith('successfully enabled 2FA/MFA');
  });

  it.each([
    ['REAUTH_FAILED', 403, 'The password or authenticator code is incorrect'],
    ['RATE_LIMITED', 429, 'Too many attempts. Wait a few minutes and try again.'],
    ['REAUTH_PASSWORD_NOT_SET', 403, 'Set a password with Forgot Password before turning on 2FA'],
  ])('explains a %s refusal and stays open', async (error, status, message) => {
    const { notes, handleComplete } = setup(() => refused(error, status));

    await userEvent.fill(page.getByLabelText('Authenticator Token'), '123456');
    await userEvent.fill(page.getByLabelText('Your password'), 'nope');
    await userEvent.click(page.getByRole('button', { name: 'Confirm Token' }));

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledWith(message));
    expect(handleComplete).not.toHaveBeenCalled();
    await expect.element(page.getByLabelText('Your password')).toHaveValue('');
  });
});
