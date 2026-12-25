import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SharedDiagram from './SharedDiagram.svelte';

describe('SharedDiagram', () => {
  it('draws the diagram without any way to change it', async () => {
    const data = {
      nodes: [
        { id: 'a', type: 'rectangle', x: 0, y: 0, w: 160, h: 80, text: 'Gateway', color: 'default' },
        { id: 'b', type: 'image', x: 0, y: 120, w: 160, h: 80, text: '', color: 'default', image: 'pic' },
      ],
      edges: [],
    };
    const xfetch = vi.fn(() =>
      Promise.resolve({
        json: () => Promise.resolve({ data: { name: 'Flow', version: 3, publishedAt: '2026-12-24T12:00:00Z', data } }),
      }),
    );
    render(SharedDiagram, { xfetch: xfetch as any, token: 'tok' });

    await expect.element(page.getByRole('heading', { name: 'Flow' })).toBeInTheDocument();
    await expect.element(page.getByText('Gateway')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/shared/diagrams/tok');
    // the image is read through the link
    expect(document.querySelector('image')!.getAttribute('href')).toBe('/api/shared/diagrams/tok/files/pic');
    await expect.element(page.getByRole('button', { name: 'Undo' })).not.toBeInTheDocument();
  });

  it('says when the link does not work', async () => {
    render(SharedDiagram, { xfetch: vi.fn(() => Promise.reject([])) as any, token: 'gone' });

    await expect.element(page.getByTestId('shared-diagram-missing')).toBeInTheDocument();
  });
});
