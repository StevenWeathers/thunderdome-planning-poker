import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import Support from './Support.svelte';

describe('Support', () => {
  it.each([
    [409, 'EXCEEDED_PENDING_TICKET_LIMIT', 'You already have 3 open tickets.'],
    [500, 'Internal error.', 'Failed to submit support ticket.'],
  ])('explains a %i response', async (status, error, message) => {
    user.create({ id: 'u1', name: 'Ada', email: 'ada@example.com', rank: 'REGISTERED' } as any);
    const danger = vi.fn();
    const xfetch = vi.fn(() =>
      Promise.reject([new Error(), new Response(JSON.stringify({ error }), { status: status as number })]),
    );

    render(Support, { xfetch, router: { route: vi.fn() }, notifications: { danger, success: vi.fn() } as any });
    await page.getByRole('textbox', { name: /inquiry|message|help/i }).fill('It does not work');
    await page.getByRole('button', { name: /submit|send/i }).click();

    await vi.waitFor(() => expect(danger).toHaveBeenCalledWith(expect.stringContaining(message as string)));
    expect(danger).toHaveBeenCalledOnce();
  });
});
