import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SketchboardThumbnail from './SketchboardThumbnail.svelte';

describe('SketchboardThumbnail', () => {
  it('reads the board when it is not given what to draw', async () => {
    const xfetch = vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data: { elements: [] } }) });
    render(SketchboardThumbnail, { xfetch, path: '/b', label: 'Release plan' });

    await expect.element(page.getByRole('img', { name: 'Release plan' })).toBeInTheDocument();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/b?preview=true'));
  });

  it('draws what it is given without reading anything', async () => {
    const xfetch = vi.fn();
    render(SketchboardThumbnail, {
      xfetch,
      path: '/b',
      label: 'Version 1',
      elements: [{ id: 'a', type: 'rect', x: 0, y: 0, w: 100, h: 60, angle: 0, z: 1, style: 'clean' }],
    });

    const canvas = page.getByRole('img', { name: 'Version 1' }).element() as HTMLCanvasElement;
    await expect
      .poll(() =>
        canvas
          .getContext('2d')!
          .getImageData(0, 0, canvas.width, canvas.height)
          .data.some(value => value > 0),
      )
      .toBe(true);
    expect(xfetch).not.toHaveBeenCalled();
  });
});
