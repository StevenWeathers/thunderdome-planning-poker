import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import SupportTickets from './SupportTickets.svelte';
import SupportTicket from './SupportTicket.svelte';

const ticket = {
  id: 't1',
  inquiry: "I can't open my retro",
  resolvedAt: null,
  createdAt: '2026-12-01T10:00:00Z',
  updatedAt: '2026-12-01T10:00:00Z',
};

const signIn = () => user.create({ id: 'u1', name: 'Ada', email: 'ada@example.com', rank: 'GUEST' } as any);
const answer = (body: object) => vi.fn(() => Promise.resolve(new Response(JSON.stringify(body))));
const props = (xfetch: any) => ({
  xfetch,
  router: { route: vi.fn() },
  notifications: { danger: vi.fn(), success: vi.fn() } as any,
});

describe('SupportTickets', () => {
  it('lists your tickets with their status, linking to each', async () => {
    signIn();
    const xfetch = answer({ data: [ticket], meta: { count: 1 } });

    render(SupportTickets, props(xfetch));

    await expect
      .element(page.getByRole('link', { name: "I can't open my retro" }))
      .toHaveAttribute('href', expect.stringContaining('/support/tickets/t1'));
    await expect.element(page.getByText('Open', { exact: true })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/support-tickets?limit=20&offset=0');
  });

  it('leads to the support page when there are none', async () => {
    signIn();

    render(SupportTickets, props(answer({ data: [], meta: { count: 0 } })));

    await expect.element(page.getByRole('link', { name: 'Contact support' })).toBeVisible();
  });
});

describe('SupportTicket', () => {
  it('shows the inquiry and status', async () => {
    signIn();
    const xfetch = answer({ data: { ...ticket, resolvedAt: '2026-12-02T10:00:00Z' } });

    render(SupportTicket, { ticketId: 't1', ...props(xfetch) });

    await expect.element(page.getByText("I can't open my retro")).toBeVisible();
    await expect.element(page.getByText('Resolved')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/support-tickets/t1');
  });

  it('says when the ticket is not there', async () => {
    signIn();
    const xfetch = vi.fn(() => Promise.reject([new Error(), new Response('{}', { status: 404 })]));

    render(SupportTicket, { ticketId: 't2', ...props(xfetch) });

    await expect.element(page.getByText('That support ticket was not found.')).toBeVisible();
  });
});
