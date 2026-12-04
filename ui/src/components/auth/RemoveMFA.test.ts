import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import RemoveMFA from './RemoveMFA.svelte';

const notifications = () => ({ success: vi.fn(), danger: vi.fn() }) as any;

describe('RemoveMFA', () => {
  it('needs a code, and sends it with the password', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response('{}')));
    const notes = notifications();
    const handleComplete = vi.fn();
    render(RemoveMFA, { xfetch, notifications: notes, handleComplete } as any);

    const remove = page.getByRole('button', { name: 'Remove', exact: true });
    await expect.element(remove).toBeDisabled();
    await userEvent.fill(page.getByLabelText('Your password'), 'hunter2');
    await userEvent.fill(page.getByLabelText('Authenticator Token'), '123456');
    await userEvent.click(remove);

    await vi.waitFor(() => expect(handleComplete).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/auth/mfa', {
      method: 'DELETE',
      body: { password: 'hunter2', passcode: '123456' },
    });
    expect(notes.success).toHaveBeenCalledWith('2FA/MFA successfully removed');
  });

  it.each([
    [403, 'REAUTH_FAILED', 'The password or authenticator code is incorrect'],
    [429, 'RATE_LIMITED', 'Too many attempts. Wait a few minutes and try again.'],
    [429, 'MFA_ATTEMPTS_EXCEEDED', 'Too many incorrect codes. Logging in is temporarily blocked, try again later.'],
  ])('explains a %i refusal and stays open', async (status, error, message) => {
    const xfetch = vi.fn(() => Promise.reject([new Error('no'), new Response(JSON.stringify({ error }), { status })]));
    const notes = notifications();
    const handleComplete = vi.fn();
    render(RemoveMFA, { xfetch, notifications: notes, handleComplete } as any);

    await userEvent.fill(page.getByLabelText('Authenticator Token'), '000000');
    await userEvent.click(page.getByRole('button', { name: 'Remove', exact: true }));

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledWith(message));
    expect(handleComplete).not.toHaveBeenCalled();
  });
});
