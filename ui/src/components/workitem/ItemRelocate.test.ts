import { render } from 'vitest-browser-svelte';
import { describe, expect, it, vi } from 'vitest';
import ItemDetail from './ItemDetail.svelte';

describe('opening an item that was moved to another project', () => {
  it('follows the link to where the item is now', async () => {
    const xfetch = vi.fn((url: string) => {
      if (url === '/api/work-items/item-1/location') {
        return Promise.resolve({
          json: () => Promise.resolve({ data: { projectId: 'p2', itemId: 'item-1', itemKey: 'WEB-7' } }),
        } as Response);
      }
      return Promise.reject([new Error(), { status: 404 }]);
    });
    const onMoved = vi.fn();

    render(ItemDetail, {
      projectId: 'p1',
      itemId: 'item-1',
      onDeleted: vi.fn(),
      onMoved,
      xfetch: xfetch as any,
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
    });

    await vi.waitFor(() => expect(onMoved).toHaveBeenCalledWith({ projectId: 'p2', itemId: 'item-1' }));
  });
});
