import { describe, expect, it, vi } from 'vitest';

import { align, distribute, move, movingWith, setGroup, snapToShapes } from './diagramEdit';
import { applyOps, diffData } from './diagramOps';
import { diagramSvg, edgePoints, fitNode, labelPlace } from './diagramRender';
import { DiagramSession } from './diagramSession';
import type { DiagramData, DiagramEdge, DiagramNode } from '../../types/diagram';

const node = (id: string, x: number, y: number, extra: Partial<DiagramNode> = {}): DiagramNode => ({
  id,
  type: 'rectangle',
  x,
  y,
  w: 100,
  h: 60,
  text: id,
  color: 'default',
  ...extra,
});
const edge: DiagramEdge = { id: 'e', from: 'a', to: 'b', text: '', route: 'elbow', arrows: 'end', dashed: false };
const start: DiagramData = { nodes: [node('a', 0, 0), node('b', 300, 200)], edges: [edge] };
const state = { name: 'n', data: start };

describe('diagram changes', () => {
  it('holds only what differs, and makes one drawing into another', () => {
    const after: DiagramData = {
      nodes: [node('c', 5, 5), { ...start.nodes[0], color: 'red' }],
      edges: [],
    };
    const ops = diffData(start, after);

    expect(ops).toContainEqual({ op: 'set', id: 'a', fields: { color: 'red' } });
    expect(applyOps(state, ops).data).toEqual(after);
    expect(applyOps({ name: 'n', data: after }, diffData(after, start)).data).toEqual(start);
  });

  it('keeps both changes when two people change different things of a shape', () => {
    const moved = applyOps(state, [{ op: 'set', id: 'a', fields: { x: 50 } }]);
    const both = applyOps(moved, [{ op: 'set', id: 'a', fields: { color: 'blue' } }]);

    expect(both.data.nodes[0]).toMatchObject({ x: 50, color: 'blue' });
  });

  it('passes over what was removed, taking its connectors', () => {
    const next = applyOps(state, [
      { op: 'remove', id: 'a' },
      { op: 'set', id: 'a', fields: { x: 9 } },
    ]);

    expect(next.data.nodes.map(n => n.id)).toEqual(['b']);
    expect(next.data.edges).toEqual([]);
  });
});

describe('diagram session', () => {
  const open = () => {
    const send = vi.fn();
    const session = new DiagramSession('me', send);
    session.load({ name: 'n', data: start, revision: 1 });
    return { session, send };
  };
  const x = (session: DiagramSession) => session.view.data.nodes[0].x;
  const set = (value: number) => [{ op: 'set' as const, id: 'a', fields: { x: value } }];

  it('draws what was sent over what others changed, until it is heard back', () => {
    const { session } = open();
    session.commit(set(10));
    session.receive({ revision: 2, clientId: 'them', seq: 1, ops: set(99) });
    // ours was made after theirs as far as is known here
    expect(x(session)).toBe(10);
    expect(session.saved).toBe(false);

    session.receive({ revision: 3, clientId: 'me', seq: 1, ops: set(10) });
    expect(x(session)).toBe(10);
    expect(session.saved).toBe(true);
    expect(session.revision).toBe(3);
  });

  it('applies changes in the order of their revisions', () => {
    const { session } = open();
    session.receive({ revision: 3, clientId: 'them', seq: 2, ops: set(30) });
    expect(session.behind).toBe(true);
    expect(x(session)).toBe(0);

    session.receive({ revision: 2, clientId: 'them', seq: 1, ops: set(20) });
    expect(x(session)).toBe(30);
    expect(session.behind).toBe(false);
  });

  it('sends again what was not heard back, and drops what was refused', () => {
    const { session, send } = open();
    session.commit(set(10));
    session.resend();
    expect(send).toHaveBeenCalledTimes(2);

    session.discard();
    expect(x(session)).toBe(0);
  });
});

describe('diagram connectors and layout', () => {
  const [a, b] = start.nodes;

  it('leaves and arrives by the sides asked for', () => {
    const points = edgePoints({ ...edge, fromSide: 'top', toSide: 'top' }, a, b);
    expect(points[0]).toEqual([50, 0]);
    expect(points[points.length - 1]).toEqual([350, 200]);
    // up and over, clear of both
    expect(Math.min(...points.map(p => p[1]))).toBeLessThan(0);
  });

  it('runs through its bends at right angles', () => {
    const points = edgePoints({ ...edge, points: [{ x: 200, y: 120 }] }, a, b);
    expect(points).toContainEqual([200, 120]);
    for (let i = 1; i < points.length; i++) {
      expect(points[i][0] === points[i - 1][0] || points[i][1] === points[i - 1][1]).toBe(true);
    }
  });

  it('labels a straight connector at its middle', () => {
    const level = [node('a', 0, 0), node('b', 400, 0)];
    expect(labelPlace(edge, level[0], level[1])).toMatchObject({ x: 250, y: 30, level: true });
  });

  it('moves groups, containers and bends together', () => {
    const data: DiagramData = {
      nodes: [node('a', 0, 0, { group: 'g' }), node('b', 300, 200, { group: 'g' })],
      edges: [{ ...edge, points: [{ x: 10, y: 10 }] }],
    };
    const next = move(data, movingWith(data, new Set(['a'])), 10, 0);
    expect(next.nodes.map(n => n.x)).toEqual([10, 310]);
    expect(next.edges[0].points).toEqual([{ x: 20, y: 10 }]);
    expect(setGroup(data, new Set(['a', 'b']), undefined).nodes[0].group).toBeUndefined();
  });

  it('lines shapes up and spaces them evenly', () => {
    const data = { nodes: [node('a', 0, 0), node('b', 130, 40), node('c', 500, 90)], edges: [] };
    const all = new Set(['a', 'b', 'c']);
    expect(align(data, all, 'top').nodes.map(n => n.y)).toEqual([0, 0, 0]);
    expect(distribute(data, all, 'x').nodes.map(n => n.x)).toEqual([0, 250, 500]);
  });

  it('snaps a move to another shape and says where', () => {
    const { dy, guides } = snapToShapes(start, new Set(['a']), 0, 197);
    expect(dy).toBe(200);
    expect(guides).toContainEqual(expect.objectContaining({ axis: 'y' }));
  });

  it('draws cards, tables, steps, links, notes and database heads', () => {
    const card = fitNode(
      node('a', 0, 0, { type: 'card', text: 'Build image\nonce', caption: 'CircleCI', step: 1, w: 200, h: 40 }),
    );
    expect(card.h).toBeGreaterThan(40);
    const table = fitNode(node('b', 300, 0, { type: 'table', text: 'users\nid uuid PK', h: 30 }));
    const { svg } = diagramSvg({
      nodes: [
        card,
        table,
        node('n', 0, 300, { type: 'note', text: 'one click' }),
        node('g', 0, 500, {
          w: 300,
          type: 'group',
          text: 'aws cluster',
          link: { type: 'service', id: 's', label: 'Billing' },
        }),
      ],
      edges: [{ ...edge, text: 'writes', dashed: true, color: 'red', endHead: 'zeroOrMany', startHead: 'one' }],
    });

    for (const expected of ['CIRCLECI', '>1</text>', '>uuid</text>', 'AWS CLUSTER', 'Billing', 'font-style="italic"']) {
      expect(svg).toContain(expected);
    }
    // the label of a colored line takes its color
    expect(svg).toContain('fill="#b91c1c">writes');
  });
});
