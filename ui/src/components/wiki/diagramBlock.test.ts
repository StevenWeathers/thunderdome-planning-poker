import { describe, expect, it, vi } from 'vitest';
import { diagramBlock, diagramToken, parseDiagramToken } from './diagramBlock';
import { renderWikiBlocks } from './wikiBlocks';

const projectId = '2a0b7a53-7a34-4b4e-9a3a-1c2e6f0f9b11';
const ref = {
  diagramId: '7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55',
  version: 3,
};

function shown(read: Parameters<typeof renderWikiBlocks>[1]) {
  const root = document.createElement('div');
  root.innerHTML = `<p>${diagramToken(ref)}</p>`;
  document.body.replaceChildren(root);

  return { root, stop: renderWikiBlocks(root, read) };
}

const data = { nodes: [{ id: 'a', type: 'queue', x: 0, y: 0, w: 100, h: 60, text: 'jobs', color: 'blue' }], edges: [] };

describe('diagram block', () => {
  it('reads back what it writes and nothing else', () => {
    expect(parseDiagramToken(diagramToken(ref))).toEqual(ref);
    expect(parseDiagramToken(`{{diagram:${ref.diagramId}:0}}`)).toBeNull();
    expect(parseDiagramToken('{{diagram:../x:1}}')).toBeNull();
  });

  it('shows the version named, with a link to the diagram, and puts the text back', async () => {
    const diagram = vi.fn().mockResolvedValue({ projectId, name: 'Flow', data });
    const { root, stop } = shown({ diagram });

    await expect.poll(() => root.querySelector('figcaption')?.textContent).toContain('Flow');
    expect(diagram).toHaveBeenCalledWith(ref);
    expect(root.querySelector('a')?.getAttribute('href')).toContain(`/${projectId}/diagrams/${ref.diagramId}`);
    expect(root.querySelector('img')?.src).toContain('jobs');

    stop();
    expect(root.textContent).toBe(diagramToken(ref));
  });

  it('says when the reader cannot have it', async () => {
    const { root } = shown({ diagram: vi.fn().mockRejectedValue([new Error(), { status: 403 }]) });

    await expect.poll(() => root.textContent).not.toContain('…');
    expect(root.querySelector('img')).toBeNull();
    expect(root.querySelector('[data-testid="wiki-diagram-block"]')?.textContent).toBeTruthy();
  });
});

describe('diagramBlock', () => {
  it('links the diagrams its shapes lead to under the drawing', async () => {
    const link = { type: 'diagram' as const, id: 'detail', label: 'Payments' };
    const node = {
      id: 'a',
      type: 'server' as const,
      x: 0,
      y: 0,
      w: 160,
      h: 80,
      text: 'API',
      color: 'default' as const,
    };
    const box = diagramBlock(
      { diagramId: 'd', version: 1 },
      async () => ({
        projectId: 'p',
        name: 'Overview',
        data: {
          nodes: [
            { ...node, link },
            { ...node, id: 'b', y: 200, link },
          ],
          edges: [],
        },
      }),
      () => false,
    );

    await vi.waitFor(() => expect(box.querySelectorAll('[data-testid="wiki-diagram-details"] a')).toHaveLength(1));
    const to = box.querySelector<HTMLAnchorElement>('[data-testid="wiki-diagram-details"] a')!;
    expect(to.textContent).toBe('Payments');
    expect(to.getAttribute('href')).toBe('/projects/p/diagrams/detail');
  });
});
