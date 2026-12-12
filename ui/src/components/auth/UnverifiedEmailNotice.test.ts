import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import UnverifiedEmailNotice from './UnverifiedEmailNotice.svelte';

const notifications = () =>
  ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), show: vi.fn(), removeToast: vi.fn() }) as any;

describe('UnverifiedEmailNotice', () => {
  it('explains that the email has to be verified', async () => {
    render(UnverifiedEmailNotice, { xfetch: vi.fn(), notifications: notifications() });

    const notice = page.getByTestId('email-not-verified');
    await expect.element(notice).toBeInTheDocument();
    await expect.element(notice).toHaveAttribute('role', 'alert');
  });

  it('starts with the email they tried to sign in with', async () => {
    render(UnverifiedEmailNotice, {
      xfetch: vi.fn(),
      notifications: notifications(),
      initialEmail: 'thor@example.com',
    });

    await expect.element(page.getByTestId('verify-resend-email')).toHaveValue('thor@example.com');
  });

  it('asks for a new link for the email and says it was sent', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response('{}')));
    const notes = notifications();
    render(UnverifiedEmailNotice, { xfetch, notifications: notes, initialEmail: 'thor@example.com' });

    await userEvent.click(page.getByTestId('verify-resend'));

    await vi.waitFor(() => expect(notes.success).toHaveBeenCalledTimes(1));
    expect(xfetch).toHaveBeenCalledWith(
      '/api/auth/verify/resend',
      expect.objectContaining({ body: { email: 'thor@example.com' } }),
    );
    expect(notes.danger).not.toHaveBeenCalled();
  });

  it('sends the email they typed instead', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response('{}')));
    render(UnverifiedEmailNotice, { xfetch, notifications: notifications(), initialEmail: 'thor@example.com' });

    await userEvent.fill(page.getByTestId('verify-resend-email'), 'odin@example.com');
    await userEvent.click(page.getByTestId('verify-resend'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith(
      '/api/auth/verify/resend',
      expect.objectContaining({ body: { email: 'odin@example.com' } }),
    );
  });

  it('does not send without an email', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response('{}')));
    render(UnverifiedEmailNotice, { xfetch, notifications: notifications() });

    await userEvent.click(page.getByTestId('verify-resend'));

    expect(xfetch).not.toHaveBeenCalled();
  });

  it('says so when the request fails, and can be tried again', async () => {
    const xfetch = vi.fn(() => Promise.reject([new Error('limited'), new Response('{}', { status: 429 })]));
    const notes = notifications();
    render(UnverifiedEmailNotice, { xfetch, notifications: notes, initialEmail: 'thor@example.com' });

    await userEvent.click(page.getByTestId('verify-resend'));

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledTimes(1));
    expect(notes.success).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('verify-resend')).toBeEnabled();
  });

  it('cannot be sent twice while it is sending', async () => {
    let finish: (r: Response) => void = () => {};
    const xfetch = vi.fn(() => new Promise<Response>(resolve => (finish = resolve)));
    render(UnverifiedEmailNotice, { xfetch, notifications: notifications(), initialEmail: 'thor@example.com' });

    await userEvent.click(page.getByTestId('verify-resend'));
    await expect.element(page.getByTestId('verify-resend')).toBeDisabled();
    finish(new Response('{}'));

    await expect.element(page.getByTestId('verify-resend')).toBeEnabled();
    expect(xfetch).toHaveBeenCalledTimes(1);
  });
});
