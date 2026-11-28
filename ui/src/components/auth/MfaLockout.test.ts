import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import LoginForm from './LoginForm.svelte';
import MagicLinkPage from '../../pages/user/MagicLink.svelte';

const tooMany = 'Logging in is temporarily blocked';
const notifications = () => ({ danger: vi.fn() }) as any;

// the first call is the first login step, every later one is a rejected passcode
const lockedOut = () =>
  vi
    .fn()
    .mockResolvedValueOnce(
      new Response(JSON.stringify({ data: { user: { id: 'u1' }, mfaRequired: true, sessionId: 's1' } })),
    )
    .mockRejectedValue([new Error(), { status: 429 }]);

describe('2FA lockout', () => {
  it('returns to the login form', async () => {
    const n = notifications();
    render(LoginForm, { router: { route: vi.fn() }, xfetch: lockedOut(), notifications: n });

    await userEvent.fill(page.getByTestId('username'), 'thor@example.com');
    await userEvent.fill(page.getByTestId('password'), 'secret123');
    await userEvent.click(page.getByTestId('login'));
    await userEvent.fill(page.getByPlaceholder('Enter code'), '000000');
    await userEvent.click(page.getByRole('button', { name: 'Login' }));

    await expect.element(page.getByTestId('password')).toBeInTheDocument();
    expect(n.danger).toHaveBeenCalledWith(expect.stringContaining(tooMany));
  });

  it('is explained on the magic link page', async () => {
    render(MagicLinkPage, {
      xfetch: lockedOut(),
      router: { route: vi.fn() },
      notifications: notifications(),
      token: 'abc',
    });

    await userEvent.click(page.getByTestId('magic-link-login'));
    await userEvent.fill(page.getByPlaceholder('Enter code'), '000000');
    await userEvent.click(page.getByRole('button', { name: 'Login' }));

    await expect.element(page.getByRole('alert')).toHaveTextContent(tooMany);
  });
});
