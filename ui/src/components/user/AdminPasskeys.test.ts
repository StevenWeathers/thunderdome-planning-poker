import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import AdminPasskeys from './AdminPasskeys.svelte';

const respond = (data: any) => Promise.resolve(new Response(JSON.stringify({ data })));
const laptop = { id: 'p1', name: 'Work laptop', createdDate: '2026-01-02T10:00:00Z', lastUsedDate: null };

describe('AdminPasskeys', () => {
  it('lists the passkeys of the user', async () => {
    const xfetch = vi.fn(() => respond([laptop]));
    render(AdminPasskeys, { userId: 'u1', xfetch, notifications: { success: vi.fn(), danger: vi.fn() } } as any);

    await expect.element(page.getByText('Work laptop')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/admin/users/u1/passkeys');
  });

  it('removes a passkey once confirmed', async () => {
    const xfetch = vi.fn((endpoint: string) => (endpoint.endsWith('/passkeys') ? respond([laptop]) : respond(null)));
    const notes = { success: vi.fn(), danger: vi.fn() };
    render(AdminPasskeys, { userId: 'u1', xfetch, notifications: notes } as any);

    await userEvent.click(page.getByRole('button', { name: 'Remove Work laptop' }));
    await expect.element(page.getByText(/sessions will also end/)).toBeInTheDocument();
    await userEvent.click(page.getByRole('button', { name: 'Remove', exact: true }));

    await vi.waitFor(() => expect(page.getByText('Work laptop').query()).toBeNull());
    expect(xfetch).toHaveBeenCalledWith('/api/admin/users/u1/passkeys/p1', { method: 'DELETE' });
    expect(notes.success).toHaveBeenCalledWith('Passkey removed');
  });
});
