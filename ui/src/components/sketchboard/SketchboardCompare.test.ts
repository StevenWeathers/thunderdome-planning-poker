import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SketchboardCompare from './SketchboardCompare.svelte';
import type { SketchElement } from './sketchModel';

const rect = (id: string, x: number, text = ''): SketchElement => ({
  id,
  type: 'rect',
  x,
  y: 0,
  w: 100,
  h: 60,
  angle: 0,
  z: 1,
  style: 'sketchy',
  text,
});

describe('SketchboardCompare', () => {
  it('lists what differs between a version and the board now', async () => {
    const xfetch = vi.fn().mockResolvedValue({
      json: () =>
        Promise.resolve({ data: { content: { background: '', elements: [rect('a', 0), rect('b', 200, 'Old')] } } }),
    });
    render(SketchboardCompare, {
      xfetch,
      notifications: { danger: vi.fn() } as never,
      path: '/b',
      current: { background: '', elements: [rect('a', 50), rect('c', 400, 'New')] },
      versions: [{ version: 1 }] as never,
      version: 1,
      onBack: vi.fn(),
    });

    await expect.poll(() => page.getByTestId('sketchboard-compare-side').elements().length).toBe(2);
    const kinds = page
      .getByTestId('sketchboard-change')
      .elements()
      .map(change => change.getAttribute('data-kind'));
    expect(kinds.sort()).toEqual(['added', 'moved', 'removed']);

    // a version against itself differs in nothing
    await page.getByTestId('sketchboard-compare-to').selectOptions('1');
    await expect.element(page.getByTestId('sketchboard-compare-same')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledExactlyOnceWith('/b/versions/1');
  });
});
