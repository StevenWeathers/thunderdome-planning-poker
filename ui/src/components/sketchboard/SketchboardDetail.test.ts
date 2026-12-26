import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SketchboardDetail from './SketchboardDetail.svelte';
import type { LiveHandlers } from './sketchLive';

const board = { id: 's1', name: 'Ideas', description: '', revision: 3, elements: [] };

function setup() {
  const xfetch = vi.fn(async (_: string, config?: { method?: string }) => ({
    json: async () => ({ data: config?.method === 'PATCH' ? { revision: 4 } : board }),
  }));
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };
  const live = { id: 'me', presence: vi.fn(), claim: vi.fn(), release: vi.fn(), close: vi.fn() };
  let others!: LiveHandlers;
  const connect = vi.fn((_: string, handlers: LiveHandlers) => {
    others = handlers;
    return live;
  });
  render(SketchboardDetail, {
    xfetch: xfetch as any,
    notifications: notifications as any,
    apiPrefix: '/api/teams/t1',
    sketchboardId: 's1',
    connect,
  });

  return { xfetch, live, connect, others: () => others };
}

describe('SketchboardDetail', () => {
  it('saves what is drawn, saying which tab drew it', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Components', exact: true }));
    await userEvent.click(page.getByRole('button', { name: 'Card', exact: true }));
    await userEvent.click(page.getByTestId('sketchboard-canvas'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/sketchboards/s1/elements', {
        method: 'PATCH',
        body: expect.objectContaining({ clientId: 'me' }),
      }),
    );
    await expect.element(page.getByTestId('sketchboard-state')).toHaveTextContent('All changes saved');
  });

  it('shows who else is here, and says when the board is deleted', async () => {
    const { connect, others } = setup();
    await vi.waitFor(() => expect(connect).toHaveBeenCalledWith('/api/teams/t1/sketchboards/s1', expect.anything()));

    others().others([{ id: 'x', userId: 'u2', name: 'Bob', color: '#000000', selected: [], draft: [], editing: [] }]);
    await expect.element(page.getByRole('button', { name: 'Bob' })).toBeVisible();

    others().gone();
    await expect.element(page.getByRole('alert')).toHaveTextContent('Sketchboard deleted.');
  });
});
