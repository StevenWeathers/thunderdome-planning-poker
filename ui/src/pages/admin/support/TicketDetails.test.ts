import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../../stores';
import TicketDetails from './TicketDetails.svelte';

describe('TicketDetails', () => {
  it('loads the other ticket when moved to it', async () => {
    user.create({ id: 'u1', name: 'Admin', rank: 'ADMIN' } as any);
    const xfetch = vi.fn((endpoint: string) => {
      const id = endpoint.split('/').pop();
      const data = endpoint.includes('admin-users')
        ? []
        : { id, userId: null, fullName: `Customer ${id}`, email: 'a@example.com', inquiry: 'Help', assignedTo: null };

      return Promise.resolve(new Response(JSON.stringify({ data })));
    });

    const { rerender } = render(TicketDetails, {
      ticketId: 's1',
      xfetch,
      router: { route: vi.fn() },
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
    });
    await expect.element(page.getByText('Customer s1')).toBeVisible();

    await rerender({ ticketId: 's2' });

    await expect.element(page.getByText('Customer s2')).toBeVisible();
    expect(page.getByText('Customer s1').query()).toBeNull();
    expect(xfetch.mock.calls.filter(([endpoint]) => endpoint.includes('admin-users'))).toHaveLength(1);
  });
});
