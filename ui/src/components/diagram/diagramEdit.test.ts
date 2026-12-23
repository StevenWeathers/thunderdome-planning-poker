import { describe, expect, it } from 'vitest';
import { addNode, connect, copyOf, move, movingWith, paste, remove, restack } from './diagramEdit';
import type { DiagramData } from '../../types/diagram';

function pair() {
  const first = addNode({ nodes: [], edges: [] }, 'rectangle', 100, 100, 'a');
  const second = addNode(first.data, 'database', 400, 100, 'b');
  const linked = connect(second.data, first.id, second.id);

  return { data: linked.data, a: first.id, b: second.id };
}

describe('diagram changes', () => {
  it('does not stack a new shape squarely on another', () => {
    const first = addNode({ nodes: [], edges: [] }, 'rectangle', 100, 100, '');
    const [a, b] = addNode(first.data, 'rectangle', 100, 100, '').data.nodes;

    expect([b.x - a.x, b.y - a.y]).toEqual([20, 20]);
  });

  it('connects two shapes once', () => {
    const { data, a, b } = pair();

    expect(connect(data, a, b).id).toBeNull();
    expect(connect(data, a, a).id).toBeNull();
    expect(data.edges).toHaveLength(1);
  });

  it('removes a shape with its connectors, leaving the original', () => {
    const { data, a } = pair();
    const without = remove(data, new Set([a]));

    expect(without.nodes).toHaveLength(1);
    expect(without.edges).toHaveLength(0);
    expect(data.nodes).toHaveLength(2);
  });

  it('copies shapes with the connectors between them', () => {
    const { data, a, b } = pair();
    const pasted = paste(data, copyOf(data, new Set([a, b])));

    expect(pasted.data.nodes).toHaveLength(4);
    expect(pasted.data.edges[1].from).toBe(pasted.ids[0]);
    expect(copyOf(data, new Set([a])).edges).toHaveLength(0);
  });

  it('moves what lies within a group along with it', () => {
    const group: DiagramData['nodes'][number] = {
      id: 'g',
      type: 'group',
      x: 0,
      y: 0,
      w: 300,
      h: 300,
      text: '',
      color: 'default',
    };
    const { data, a, b } = pair();
    const grouped = { ...data, nodes: [group, ...data.nodes] };
    const moving = movingWith(grouped, new Set(['g']));

    expect([...moving].sort()).toEqual(['g', a].sort());
    const moved = move(grouped, moving, 10, 0);
    expect(moved.nodes.find(n => n.id === b)).toEqual(data.nodes[1]);
    expect(moved.nodes.find(n => n.id === 'g')!.x).toBe(10);
  });

  it('restacks', () => {
    const { data, a } = pair();

    expect(restack(data, new Set([a]), 'front').nodes[1].id).toBe(a);
  });
});
