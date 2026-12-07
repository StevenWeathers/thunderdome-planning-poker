import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import ItemLabels from './ItemLabels.svelte';
import { loadLabelColors, projectLabelColors } from './labelColors';

afterEach(() => projectLabelColors.set({}));

describe('ItemLabels', () => {
  it('shows labels gray until the project says otherwise', async () => {
    render(ItemLabels, { labels: ['bug'] });

    await expect.element(page.getByTestId('item-label')).toHaveClass(/bg-gray-200/);
  });

  it('colors a label by its managed color whatever its case', async () => {
    projectLabelColors.set({ bug: 'red' });
    render(ItemLabels, { labels: ['Bug', 'ui'] });

    await expect.element(page.getByTestId('item-label').first()).toHaveClass(/bg-red-100/);
    await expect.element(page.getByTestId('item-label').nth(1)).toHaveClass(/bg-gray-200/);
  });
});

describe('loadLabelColors', () => {
  it('keeps the color of each label the project manages', async () => {
    const labels = [{ id: '1', name: 'Bug', color: 'red', itemCount: 1, createdAt: '' }];
    const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: labels }) } as Response));

    expect(await loadLabelColors(xfetch as any, '/api/projects/p1')).toEqual(labels);
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/labels');
    expect(projectLabelColors).toBeDefined();
    let colors: Record<string, string> = {};
    projectLabelColors.subscribe(value => (colors = value))();
    expect(colors).toEqual({ bug: 'red' });
  });

  it('leaves the labels gray when it fails', async () => {
    const xfetch = vi.fn(() => Promise.reject(new Error('no')));

    expect(await loadLabelColors(xfetch as any, '/api/projects/p1')).toEqual([]);
  });
});
