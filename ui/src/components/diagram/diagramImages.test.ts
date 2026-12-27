import { afterEach, describe, expect, it, vi } from 'vitest';
import { withImages } from './diagramImages';
import { nodeMarkup, diagramSvg } from './diagramRender';
import { readClip, clipText } from './diagramClipboard';
import type { DiagramData, DiagramNode } from '../../types/diagram';

const id = '7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55';
const node: DiagramNode = {
  id: 'a',
  type: 'image',
  x: 0,
  y: 0,
  w: 100,
  h: 80,
  text: 'Logo',
  color: 'default',
  image: id,
};
const data: DiagramData = { nodes: [node], edges: [] };

describe('image shapes', () => {
  afterEach(() => vi.restoreAllMocks());

  it('are fetched from the project in the editor, and held by a drawing made into an image', async () => {
    expect(nodeMarkup(node, 'light', '/api/projects/p/images/')).toContain(`href="/api/projects/p/images/${id}"`);
    expect(diagramSvg(data).svg).not.toContain('<image');

    const fetched = vi.spyOn(window, 'fetch').mockResolvedValue(new Response(new Blob(['x'], { type: 'image/png' })));
    const drawn = await withImages('/api/projects/p', data);

    expect(diagramSvg(drawn).svg).toContain('href="data:image/png;base64,eA=="');
    expect(fetched).toHaveBeenCalledWith(`/api/projects/p/images/${id}`, { credentials: 'same-origin' });
    expect(data.nodes[0].src).toBeUndefined();
  });

  it('are copied with their image, one with an unusable ID without it', () => {
    const origin = { owner: '/api/projects/p', diagramId: 'd' };
    expect(readClip(clipText(data, origin))!.data.nodes[0].image).toBe(id);
    const odd = { nodes: [{ ...node, image: '../../secrets' }], edges: [] };
    expect(readClip(clipText(odd, origin))!.data.nodes[0].image).toBeUndefined();
  });
});
