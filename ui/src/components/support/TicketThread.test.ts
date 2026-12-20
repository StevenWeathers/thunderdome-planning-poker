import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import TicketThread from './TicketThread.svelte';

const messages = [
  { id: 'm1', fromAdmin: true, authorName: 'Grace', body: 'What did you try?', createdAt: '2026-12-01T10:00:00Z' },
  { id: 'm2', fromAdmin: false, body: 'Reloading', createdAt: '2026-12-01T11:00:00Z' },
];

describe('TicketThread', () => {
  it('shows the submitter replies from support without the admin name', async () => {
    render(TicketThread, { messages, onReply: vi.fn() });

    await expect.element(page.getByText('Support', { exact: true })).toBeVisible();
    await expect.element(page.getByText('You', { exact: true })).toBeVisible();
    expect(page.getByText('Grace').query()).toBeNull();
  });

  it('shows admins who wrote each reply', async () => {
    render(TicketThread, { messages, isAdmin: true, submitterName: 'Ada', onReply: vi.fn() });

    await expect.element(page.getByText('Grace')).toBeVisible();
    await expect.element(page.getByText('Ada')).toBeVisible();
  });

  it.each([
    [true, ''],
    [false, 'Still broken'],
  ])('keeps the reply only when it was not saved (saved: %s)', async (saved, left) => {
    const onReply = vi.fn(() => Promise.resolve(saved as boolean));
    render(TicketThread, { messages: [], onReply });
    const box = page.getByRole('textbox', { name: 'Your reply' });

    await box.fill('Still broken');
    await page.getByRole('button', { name: 'Send reply' }).click();

    await vi.waitFor(() => expect(onReply).toHaveBeenCalledWith('Still broken'));
    await expect.element(box).toHaveValue(left as string);
  });

  it('explains why nothing can be replied', async () => {
    render(TicketThread, { messages: [], closedReason: 'Account deleted', onReply: vi.fn() });

    await expect.element(page.getByText('Account deleted')).toBeVisible();
    expect(page.getByRole('textbox').query()).toBeNull();
  });
});
