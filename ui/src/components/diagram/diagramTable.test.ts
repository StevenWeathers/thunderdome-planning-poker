import { describe, expect, it } from 'vitest';
import { keyRows, parseTable } from './diagramTable';
import { diagramSvg, edgePoints, fitNode } from './diagramRender';
import type { DiagramNode } from '../../types/diagram';

const table = (id: string, x: number, y: number, text: string): DiagramNode => ({
  id,
  type: 'table',
  x,
  y,
  w: 200,
  h: 120,
  text,
  color: 'default',
});

const users = table('u', 0, 0, 'users\nid uuid PK\nemail text UQ');
const orders = table('o', 400, 0, 'orders\nid bigint PK\nplaced timestamp with time zone\nuser_id uuid FK\n… +2');
const edge = { route: 'elbow' as const, keys: [{ columns: ['user_id'] }] };

describe('a table shape', () => {
  it('reads names, types and keys from its text', () => {
    expect(parseTable(orders.text).columns.map(c => [c.row, c.name, c.type, c.primary, c.foreign])).toEqual([
      [0, 'id', 'bigint', true, false],
      [1, 'placed', 'timestamp with time zone', false, false],
      [2, 'user_id', 'uuid', false, true],
    ]);
    expect(parseTable('t\n\ncode text PK FK UQ1').columns[0]).toMatchObject({ row: 1, unique: ['UQ1'] });
  });

  it('finds the rows a foreign key joins', () => {
    expect(keyRows(edge.keys, users.text, orders.text)).toEqual({ from: [0], to: [2] });
    expect(keyRows([{ columns: ['user_id'], references: ['email'] }], users.text, orders.text).from).toEqual([1]);
    expect(keyRows([{ columns: ['gone'] }], users.text, orders.text).to).toEqual([]);
  });

  it('draws keys as marks rather than words', () => {
    const { svg } = diagramSvg({ nodes: [users], edges: [] });
    expect(svg).toContain('<title>Primary key</title>');
    expect(svg).not.toContain('uuid PK');
  });

  it('is made wide enough for its longest name beside its longest type', () => {
    const wide = fitNode(table('w', 0, 0, 't\na_very_long_column_name int\nx timestamp with time zone'));
    expect(wide.w).toBeGreaterThan(400);
  });
});

describe('a foreign key connector', () => {
  it('leaves the referenced row and arrives at the referring one', () => {
    const points = edgePoints(edge, users, orders);
    expect(points[0][0]).toBe(200);
    expect(points[points.length - 1][0]).toBe(400);
    expect(points[0][1]).toBeLessThan(points[points.length - 1][1]);
  });

  it('goes round one side of tables that are above one another', () => {
    const points = edgePoints(edge, users, { ...orders, x: 0, y: 300 });
    expect(points[0][0]).toBe(200);
    expect(points[points.length - 1][0]).toBe(200);
    expect(Math.max(...points.map(p => p[0]))).toBeGreaterThan(200);
  });

  it('brackets the rows of a key of several columns', () => {
    const lines = table('l', 400, 0, 'lines\norder_id bigint PK FK\nline int PK\nuser_id uuid FK');
    const joined = { id: 'e', from: 'u', to: 'l', text: '', arrows: 'none' as const, dashed: false, route: edge.route };
    const keys = [{ columns: ['order_id', 'user_id'], references: ['id', 'email'] }];
    const points = edgePoints({ ...joined, keys }, users, lines);
    expect(points[points.length - 1][0]).toBeLessThan(400);
    expect(diagramSvg({ nodes: [users, lines], edges: [{ ...joined, keys }] }).svg).toContain('H393V');
  });

  it('meets the sides as other connectors do without keys or when held to the top', () => {
    expect(edgePoints({ route: 'straight' }, users, orders)[0]).toEqual([200, 60]);
    expect(edgePoints({ ...edge, route: 'straight', fromSide: 'top' }, users, orders)[0]).toEqual([100, 0]);
  });
});
