import { describe, expect, it } from 'vitest';
import { matchShapes } from './diagramSearch';
import type { DiagramData } from '../../types/diagram';

const base = { x: 0, y: 0, w: 100, h: 60, color: 'default' } as const;
const data: DiagramData = {
  nodes: [
    { ...base, id: 't', type: 'table', text: 'users\nid int\nEmail text' },
    { ...base, id: 's', type: 'c4System', text: 'Billing', tech: 'Go', caption: 'Sends invoices' },
  ],
  edges: [{ id: 'e', from: 't', to: 's', text: '', tech: 'gRPC', route: 'elbow', arrows: 'end', dashed: false }],
};

describe('matchShapes', () => {
  it('finds text of shapes and connectors, captions and technology', () => {
    expect(matchShapes(data, 'email')).toEqual([{ id: 't', line: 'users › Email text' }]);
    expect(matchShapes(data, 'invoices')).toEqual([{ id: 's', line: 'Sends invoices' }]);
    expect(matchShapes(data, 'grpc')).toEqual([{ id: 'e', line: 'gRPC' }]);
    expect(matchShapes(data, 'kafka')).toEqual([]);
    expect(matchShapes(data, '')).toEqual([]);
  });

  it('cuts a long line around what was found', () => {
    const long = { ...data.nodes[1], text: `${'a'.repeat(200)} needle ${'b'.repeat(200)}` };
    const [match] = matchShapes({ nodes: [long], edges: [] }, 'needle');

    expect(match.line).toContain('needle');
    expect(match.line.length).toBeLessThanOrEqual(82);
  });
});
