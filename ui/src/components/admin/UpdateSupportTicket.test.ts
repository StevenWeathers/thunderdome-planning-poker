import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import UpdateSupportTicket from './UpdateSupportTicket.svelte';

const ticket = {
  id: 't1',
  fullName: 'Ada',
  email: 'ada@example.com',
  inquiry: 'help',
  assignedTo: null,
  notes: null,
  resolvedAt: null,
  resolvedBy: null,
} as any;

describe('UpdateSupportTicket', () => {
  it('sends a resolution with a resolved ticket', async () => {
    const handleUpdate = vi.fn();
    render(UpdateSupportTicket, { ticket, adminUsers: [], handleUpdate, xfetch: vi.fn(), notifications: {} as any });
    expect(page.getByRole('textbox', { name: 'Resolution' }).query()).toBeNull();

    await page.getByText('Mark as Resolved').click();
    await page.getByRole('textbox', { name: 'Resolution' }).fill('Fixed it');
    await page.getByRole('button', { name: 'Update Ticket' }).click();

    expect(handleUpdate).toHaveBeenCalledWith('t1', expect.objectContaining({ resolution: 'Fixed it' }));
  });
});
