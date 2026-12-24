import { afterEach, describe, expect, it, vi } from 'vitest';
import { printDiagram } from './diagramPrint';
import type { DiagramData } from '../../types/diagram';

const wide: DiagramData = {
  nodes: [{ id: 'a', type: 'server', x: 0, y: 0, w: 400, h: 60, text: 'Web', color: 'default' }],
  edges: [],
};

describe('printDiagram', () => {
  afterEach(() => vi.restoreAllMocks());

  it('prints the whole drawing alone under its name, shaped to the page', async () => {
    document.title = 'Thunderdome';
    let printed: { title: string; heading?: string | null; image?: string; page?: string | null } | undefined;
    vi.spyOn(window, 'print').mockImplementation(() => {
      const root = document.querySelector('.diagram-print-root')!;
      printed = {
        title: document.title,
        heading: root.querySelector('h1')?.textContent,
        image: root.querySelector('img')?.getAttribute('src') ?? undefined,
        page: [...document.querySelectorAll('style')].at(-1)?.textContent,
      };
    });

    await printDiagram(wide, 'Checkout');

    expect(printed?.title).toBe('Checkout');
    expect(printed?.heading).toBe('Checkout');
    expect(decodeURIComponent(printed!.image!)).toContain('Web');
    expect(printed?.page).toContain('landscape');

    window.dispatchEvent(new Event('afterprint'));
    expect(document.querySelector('.diagram-print-root')).toBeNull();
    expect(document.body.classList.contains('diagram-printing')).toBe(false);
    expect(document.title).toBe('Thunderdome');
  });
});
