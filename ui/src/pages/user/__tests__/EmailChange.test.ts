import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import { user } from '../../../stores';
import ChangeEmail from '../ChangeEmail.svelte';
import VerifyNewEmail from '../VerifyNewEmail.svelte';

const notifications = () => ({ danger: vi.fn() }) as any;
const respond = (body: object) => vi.fn().mockResolvedValue(new Response(JSON.stringify(body)));
const loggedIn = () => user.create({ id: 'u1', name: 'Thor', email: 'old@example.com', rank: 'REGISTERED' } as any);

describe('email change', () => {
  afterEach(() => {
    user.delete();
    vi.restoreAllMocks();
  });

  it('sends a confirmation to the new address without changing the email', async () => {
    loggedIn();
    const update = vi.spyOn(user, 'update');
    const xfetch = respond({ data: { email: 'old@example.com' }, meta: { newEmail: 'new@example.com' } });
    render(ChangeEmail, {
      xfetch,
      notifications: notifications(),
      router: { route: vi.fn() },
      changeId: 'c1',
      verifyId: null,
    });

    await userEvent.fill(page.getByPlaceholder('Enter your new email'), 'new@example.com');
    await userEvent.click(page.getByRole('button', { name: 'Save' }));

    await expect.element(page.getByRole('status')).toHaveTextContent('confirmation link to new@example.com');
    expect(update).not.toHaveBeenCalled();
  });

  it('changes the email only once confirmed by the logged in user', async () => {
    loggedIn();
    const xfetch = respond({ data: { email: 'new@example.com' } });
    render(VerifyNewEmail, { xfetch, notifications: notifications(), token: 't1' });

    await expect.element(page.getByTestId('confirm-new-email')).toBeInTheDocument();
    expect(xfetch).not.toHaveBeenCalled();
    await userEvent.click(page.getByTestId('confirm-new-email'));

    await expect.element(page.getByRole('status')).toHaveTextContent('Email changed successfully');
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/email-change/t1/confirm', { method: 'POST' });
  });

  it('asks a logged out visitor to log in first', async () => {
    user.delete();
    render(VerifyNewEmail, { xfetch: vi.fn(), notifications: notifications(), token: 't1' });

    await expect.element(page.getByText('Log in to your account, then open the link')).toBeInTheDocument();
    expect(page.getByTestId('confirm-new-email').query()).toBeNull();
  });
});
