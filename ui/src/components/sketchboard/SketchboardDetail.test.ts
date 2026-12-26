import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SketchboardDetail from './SketchboardDetail.svelte';

const board = { id: 's1', name: 'Ideas', description: '', revision: 3, elements: [] };

function setup(revision: number) {
  const xfetch = vi.fn(async (_: string, config?: { method?: string }) => ({
    json: async () => ({ data: config?.method === 'PATCH' ? { revision } : board }),
  }));
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };
  render(SketchboardDetail, {
    xfetch: xfetch as any,
    notifications: notifications as any,
    apiPrefix: '/api/teams/t1',
    sketchboardId: 's1',
  });

  return xfetch;
}

async function addCard() {
  await userEvent.click(page.getByRole('button', { name: 'Card', exact: true }));
  await userEvent.click(page.getByTestId('sketchboard-canvas'));
}

describe('SketchboardDetail', () => {
  it('saves what is drawn', async () => {
    const xfetch = setup(4);

    await addCard();

    await expect.element(page.getByTestId('sketchboard-state')).toHaveTextContent('All changes saved');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/sketchboards/s1/elements', expect.anything()),
    );
    expect(page.getByRole('alert').query()).toBeNull();
  });

  it('says when someone else has saved the board in between', async () => {
    setup(9);

    await addCard();

    await expect.element(page.getByRole('alert')).toHaveTextContent('Someone else has changed this sketchboard.');
  });
});
