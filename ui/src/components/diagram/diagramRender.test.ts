import { describe, expect, it } from 'vitest';
import { bounds, diagramSvg, edgePoints, shapeGroups, wrapText } from './diagramRender';
import { diagramPng, fileName } from './diagramExport';
import type { DiagramData, DiagramNode } from '../../types/diagram';

const node = (id: string, x: number, y: number, over: Partial<DiagramNode> = {}): DiagramNode => ({
  id,
  type: 'rectangle',
  x,
  y,
  w: 100,
  h: 60,
  text: '',
  color: 'default',
  ...over,
});

const data: DiagramData = {
  nodes: [node('a', 0, 0, { text: '<script>"&' }), node('b', 300, 100)],
  edges: [{ id: 'e', from: 'a', to: 'b', text: 'calls', route: 'elbow', arrows: 'both', dashed: true }],
};

const parse = (svg: string) => new DOMParser().parseFromString(svg, 'image/svg+xml');

describe('diagramSvg', () => {
  it('draws every shape offered as SVG a browser can open', () => {
    const nodes = shapeGroups
      .flatMap(group => group.types)
      .map((type, i) => node(type, i * 200, 0, { type, text: type }));
    const { svg } = diagramSvg({ nodes, edges: [] });

    expect(parse(svg).querySelector('parsererror')).toBeNull();
    expect(svg).not.toContain('NaN');
    expect(svg).not.toContain('undefined');
  });

  it('keeps labels as text', () => {
    const { svg } = diagramSvg(data);
    const drawn = parse(svg);

    expect(drawn.querySelector('script')).toBeNull();
    expect(drawn.querySelector('parsererror')).toBeNull();
    expect(drawn.documentElement.textContent).toContain('<script>"&');
    expect(drawn.documentElement.textContent).toContain('calls');
  });

  it('leaves out the background when asked', () => {
    expect(diagramSvg(data).svg).toContain('height="208" fill="#ffffff"/>');
    expect(diagramSvg({ nodes: [], edges: [] }, { transparent: true }).svg).not.toContain('<rect');
  });
});

describe('geometry', () => {
  it('runs connectors between the facing sides', () => {
    const [a, b] = data.nodes;

    expect(edgePoints({ route: 'straight' }, a, b)).toEqual([
      [100, 30],
      [300, 130],
    ]);
    expect(edgePoints({ route: 'elbow' }, a, node('c', 0, 300))).toEqual([
      [50, 60],
      [50, 180],
      [50, 180],
      [50, 300],
    ]);
  });

  it('bounds everything drawn', () => {
    expect(bounds(data)).toEqual({ x: 0, y: 0, w: 400, h: 160 });
  });

  it('wraps text, breaking words too long for a line', () => {
    expect(wrapText('one two three', 60)).toEqual(['one two', 'three']);
    expect(wrapText('abcdefghij', 32)).toEqual(['abcd', 'efgh', 'ij']);
  });
});

describe('export', () => {
  it('paints a PNG at twice the size', async () => {
    const png = await diagramPng(data);
    const image = await createImageBitmap(png);

    expect(png.type).toBe('image/png');
    expect(image.width).toBe(diagramSvg(data).width * 2);
  });

  it('names files safely', () => {
    expect(fileName('a/b: c?', 'png')).toBe('a b  c.png');
    expect(fileName('  ', 'svg')).toBe('diagram.svg');
  });
});
