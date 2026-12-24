import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemDiagrams from './ItemDiagrams.svelte';

const data = { nodes: [], edges: [] };
const mine = [
  { id: 'd1', name: 'Attached flow', data, attached: true, onShape: false },
  { id: 'd2', name: 'Linked flow', data, attached: false, onShape: true },
];

function setup(readOnly = false) {
  const xfetch = vi.fn((path: string, _?: unknown) =>
    Promise.resolve({
      json: () =>
        Promise.resolve({
          data: path.endsWith('/items/i1/diagrams') ? mine : [...mine, { id: 'd3', name: 'Spare flow', data }],
        }),
    } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemDiagrams, {
    xfetch,
    notifications,
    projectPrefix: '/api/projects/p1',
    projectId: 'p1',
    itemId: 'i1',
    readOnly,
  });

  return { xfetch };
}

describe('ItemDiagrams', () => {
  it('lists the diagrams, and only an attached one can be taken off', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByRole('link', { name: 'Linked flow' })).toBeVisible();
    expect(page.getByRole('button', { name: /Remove Linked flow/ }).elements()).toHaveLength(0);

    await page.getByRole('button', { name: /Remove Attached flow/ }).click();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/diagrams/d1', { method: 'DELETE' });
  });

  it('attaches one of the project that is not yet attached', async () => {
    const { xfetch } = setup();

    await page.getByTestId('item-add-diagram').click();
    await page.getByTestId('item-diagram-choose').selectOptions('d3');

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/diagrams/d3', { method: 'PUT' });
  });

  it('offers no changes when read only', async () => {
    setup(true);

    await expect.element(page.getByRole('link', { name: 'Attached flow' })).toBeVisible();
    expect(page.getByRole('button').elements()).toHaveLength(0);
  });
});
