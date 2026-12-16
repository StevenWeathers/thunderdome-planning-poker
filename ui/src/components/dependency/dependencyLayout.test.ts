import { describe, expect, it } from 'vitest';
import { layoutGraph, nodeHeight, nodeWidth } from './dependencyLayout';

const ids = (...names: string[]) => names.map(id => ({ id }));
const at = (layout: ReturnType<typeof layoutGraph>, id: string) => layout.nodes.find(node => node.id === id)!;

describe('layoutGraph', () => {
  it('lays out nothing', () => {
    const layout = layoutGraph([], []);

    expect(layout.nodes).toEqual([]);
    expect(layout.edges).toEqual([]);
  });

  it('puts blockers to the left of what they block', () => {
    const layout = layoutGraph(ids('a', 'b', 'c'), [
      { from: 'a', to: 'b' },
      { from: 'b', to: 'c' },
    ]);

    expect(at(layout, 'a').layer).toBe(0);
    expect(at(layout, 'b').layer).toBe(1);
    expect(at(layout, 'c').layer).toBe(2);
    expect(at(layout, 'a').x).toBeLessThan(at(layout, 'b').x);
    expect(layout.width).toBeGreaterThan(3 * nodeWidth);
  });

  it('puts an item after its longest chain', () => {
    const layout = layoutGraph(ids('a', 'b', 'c'), [
      { from: 'a', to: 'b' },
      { from: 'b', to: 'c' },
      { from: 'a', to: 'c' },
    ]);

    expect(at(layout, 'c').layer).toBe(2);
  });

  it('stacks the items of a column without overlap', () => {
    const layout = layoutGraph(ids('a', 'b', 'c'), [
      { from: 'a', to: 'b' },
      { from: 'a', to: 'c' },
    ]);
    const [b, c] = [at(layout, 'b'), at(layout, 'c')];

    expect(b.x).toBe(c.x);
    expect(Math.abs(b.y - c.y)).toBeGreaterThanOrEqual(nodeHeight);
    expect(layout.height).toBeGreaterThanOrEqual(2 * nodeHeight);
  });

  it('terminates on a cycle and marks the edge that closes it', () => {
    const layout = layoutGraph(ids('a', 'b', 'c'), [
      { from: 'a', to: 'b' },
      { from: 'b', to: 'c' },
      { from: 'c', to: 'a' },
    ]);

    expect(layout.nodes).toHaveLength(3);
    expect(layout.edges.filter(edge => edge.back)).toHaveLength(1);
  });

  it('leaves out edges to items that are not there', () => {
    const layout = layoutGraph(ids('a'), [{ from: 'a', to: 'gone' }]);

    expect(layout.edges).toEqual([]);
  });

  it('draws an edge from the right of the blocker to the left of the blocked', () => {
    const layout = layoutGraph(ids('a', 'b'), [{ from: 'a', to: 'b' }]);

    expect(layout.edges[0].path.startsWith(`M ${at(layout, 'a').x + nodeWidth} `)).toBe(true);
  });
});
