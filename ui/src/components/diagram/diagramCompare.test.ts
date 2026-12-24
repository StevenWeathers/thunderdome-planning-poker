import { describe, expect, it } from 'vitest';
import { compareDiagrams, compareImage } from './diagramCompare';
import type { DiagramData, DiagramEdge, DiagramNode } from '../../types/diagram';

const node = (id: string, patch: Partial<DiagramNode> = {}): DiagramNode => ({
  id,
  type: 'server',
  x: 0,
  y: 0,
  w: 100,
  h: 60,
  text: id,
  color: 'default',
  ...patch,
});
const edge: DiagramEdge = { id: 'e', from: 'a', to: 'b', text: '', route: 'elbow', arrows: 'end', dashed: false };

describe('compareDiagrams', () => {
  const before: DiagramData = { nodes: [node('a'), node('b'), node('c'), node('d')], edges: [edge] };
  const after: DiagramData = {
    nodes: [
      node('a', { x: 40 }),
      node('b', { text: 'Orders' }),
      node('d', { x: 20, color: 'red' }),
      node('f', { x: 300 }),
    ],
    edges: [],
  };

  it('tells what was added, removed, changed and only moved', () => {
    expect(compareDiagrams(before, after).map(c => [c.item.id, c.kind, !!c.moved])).toEqual([
      ['a', 'moved', false],
      ['b', 'changed', false],
      ['d', 'changed', true],
      ['f', 'added', false],
      ['c', 'removed', false],
      ['e', 'removed', false],
    ]);
  });

  it('finds nothing between a drawing and itself, however its fields are ordered', () => {
    const { text, ...rest } = node('a');
    expect(compareDiagrams({ nodes: [node('a')], edges: [] }, { nodes: [{ text, ...rest }], edges: [] })).toEqual([]);
  });

  it('draws what was removed along with what there is now', () => {
    const svg = decodeURIComponent(compareImage(before, after).src);

    expect(svg).toContain('Orders');
    expect(svg).toContain('>c<');
    expect(svg).toContain('stroke-dasharray="8 5"');
    expect(svg.endsWith('</svg>')).toBe(true);
  });
});
