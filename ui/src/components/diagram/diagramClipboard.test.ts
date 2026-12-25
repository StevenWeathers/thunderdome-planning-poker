import { describe, expect, it } from 'vitest';
import { clipText, pasteable, readClip } from './diagramClipboard';
import type { DiagramData, DiagramNode } from '../../types/diagram';

const origin = { projectId: 'p', diagramId: 'd' };
const node = (id: string, more: Partial<DiagramNode> = {}): DiagramNode => ({
  id,
  type: 'server',
  x: 0,
  y: 0,
  w: 100,
  h: 60,
  text: id,
  color: 'default',
  ...more,
});
const edge = { id: 'e', from: 'a', to: 'b', text: '', route: 'elbow', arrows: 'end', dashed: false } as const;
const data: DiagramData = {
  nodes: [node('a', { link: { type: 'workItem', id: 'i', label: 'POC-1' }, step: 1 }), node('b')],
  edges: [edge],
};

describe('diagram clipboard', () => {
  it('reads back what was copied', () => {
    expect(readClip(clipText(data, origin))).toEqual({ ...origin, data });
  });

  it('ignores anything else', () => {
    for (const text of [
      '',
      'hello',
      '{"nodes":[]}',
      '[1]',
      'null',
      clipText({ nodes: [], edges: [] }, origin),
      clipText({ nodes: [node('a', { type: 'blob' as any })], edges: [] }, origin),
      clipText({ nodes: [node('a', { x: 1e9 })], edges: [] }, origin),
      clipText({ nodes: [node('a'), node('a')], edges: [] }, origin),
    ]) {
      expect(readClip(text), text).toBeNull();
    }
  });

  it('takes only what a diagram can hold', () => {
    const read = readClip(
      clipText(
        {
          nodes: [node('a', { onclick: 'x', step: -1 } as any), node('b')],
          edges: [edge, { ...edge, id: 'f', to: 'gone' }],
        },
        origin,
      ),
    )!;

    expect(read.data.nodes[0]).toEqual(node('a'));
    expect(read.data.edges).toEqual([edge]);
  });

  it('keeps links within the project, and none to the diagram itself', () => {
    const clip = readClip(clipText(data, origin))!;
    expect(pasteable(clip, { projectId: 'p', diagramId: 'other' }).nodes[0].link).toBeDefined();
    expect(pasteable(clip, { projectId: 'q', diagramId: 'other' }).nodes[0].link).toBeUndefined();

    clip.data.nodes[0].link = { type: 'diagram', id: 'd2', label: 'Detail' };
    expect(pasteable(clip, { projectId: 'p', diagramId: 'd2' }).nodes[0].link).toBeUndefined();
  });
});
