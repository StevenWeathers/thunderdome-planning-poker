import { describe, expect, it } from 'vitest';
import { editColumns, keyRows, parseTable, writeTable, type EditColumn } from './diagramTable';
import { diagramSvg, edgePoints, fitNode } from './diagramRender';
import type { DiagramData, DiagramNode } from '../../types/diagram';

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

describe('editing a table', () => {
  const data = {
    nodes: [users, table('o', 400, 0, 'orders\nid bigint PK\nuser_id uuid FK')],
    edges: [] as DiagramData['edges'],
  };
  const change = (from: DiagramData, id: string, edit: (columns: EditColumn[]) => EditColumn[]) =>
    writeTable(from, id, parseTable(from.nodes.find(n => n.id === id)!.text).name, edit(editColumns(from, id)));
  const referred = change(data, 'o', columns =>
    columns.map(c => (c.name === 'user_id' ? { ...c, references: { table: 'u', column: 'id' } } : c)),
  );

  it('draws a connector for a new reference and removes it with the reference', () => {
    expect(referred.edges).toMatchObject([
      { from: 'u', to: 'o', keys: [{ columns: ['user_id'] }], startHead: 'zeroOrOne', endHead: 'zeroOrMany' },
    ]);
    expect(editColumns(referred, 'o')[1].references).toEqual({ table: 'u', column: 'id' });
    expect(change(referred, 'o', columns => columns.map(c => ({ ...c, references: undefined }))).edges).toEqual([]);
  });

  it('leaves the connector be when nothing about its keys changes', () => {
    expect(change(referred, 'o', columns => columns).edges[0]).toBe(referred.edges[0]);
    expect(change(referred, 'u', columns => columns).edges[0]).toBe(referred.edges[0]);
  });

  it('keeps keys to columns that are renamed, on either side', () => {
    const child = change(referred, 'o', columns =>
      columns.map(c => (c.name === 'user_id' ? { ...c, name: 'buyer id' } : c)),
    );
    expect(child.nodes[1].text).toBe('orders\nid bigint PK\nbuyer_id uuid FK');
    expect(child.edges[0].keys).toEqual([{ columns: ['buyer_id'] }]);
    const parent = change(referred, 'u', columns => columns.map(c => (c.name === 'id' ? { ...c, name: 'uid' } : c)));
    expect(parent.edges[0].keys).toEqual([{ columns: ['user_id'] }]);
    const moved = change(referred, 'u', columns => columns.map(c => ({ ...c, primary: c.name === 'email' })));
    expect(moved.edges[0].keys).toEqual([{ columns: ['user_id'], references: ['id'] }]);
  });

  it('removes a key with the column it refers to', () => {
    expect(change(referred, 'u', columns => columns.filter(c => c.name !== 'id')).edges).toEqual([]);
  });

  it('uses a connector drawn by hand, turning it to point at the table with the key', () => {
    const hand = {
      ...data,
      edges: [
        { id: 'h', from: 'o', to: 'u', text: 'buys', route: 'elbow', arrows: 'end', dashed: false, fromSide: 'left' },
      ] as DiagramData['edges'],
    };
    const next = change(hand, 'o', columns =>
      columns.map(c => (c.name === 'user_id' ? { ...c, references: { table: 'u', column: 'id' } } : c)),
    );
    expect(next.edges).toMatchObject([{ id: 'h', from: 'u', to: 'o', toSide: 'left', text: 'buys' }]);
    expect(next.edges[0]).not.toHaveProperty('fromSide');
  });

  it('makes one key of columns that refer to the whole of a primary key', () => {
    const lines = {
      nodes: [
        table('o', 0, 0, 'lines\norder_id int PK\nline int PK'),
        table('s', 400, 0, 'shipments\norder_id int\nline int'),
      ],
      edges: [],
    };
    const next = change(lines, 's', columns =>
      columns.map(c => ({ ...c, foreign: true, references: { table: 'o', column: c.name } })),
    );
    expect(next.edges).toMatchObject([{ text: 'order_id, line', keys: [{ columns: ['order_id', 'line'] }] }]);
  });
});

describe('a table’s constraints', () => {
  const data: DiagramData = {
    nodes: [
      table('u', 0, 0, 'users\nid uuid PK'),
      table('o', 400, 0, 'orders\nid bigint PK\nuser_id uuid FK\nparent bigint\nplaced timestamptz'),
    ],
    edges: [],
  };
  const columns = editColumns(data, 'o').map(c => {
    if (c.name === 'user_id')
      return { ...c, required: true, references: { table: 'u', column: 'id' }, onDelete: 'cascade' as const };
    if (c.name === 'parent') return { ...c, foreign: true, references: { table: 'o', column: 'id' } };
    if (c.name === 'placed') return { ...c, default: 'now()' };
    return c;
  });
  const saved = writeTable(data, 'o', 'orders', columns, {
    checks: ['id > 0'],
    indexes: [{ columns: ['user_id'] }],
  });
  const orders = saved.nodes[1];

  it('keeps what the text can’t say beside it, a key to itself among them', () => {
    expect(orders.text).toBe('orders\nid bigint PK\nuser_id uuid FK NN\nparent bigint FK\nplaced timestamptz');
    expect(orders.table).toEqual({
      defaults: { placed: 'now()' },
      checks: ['id > 0'],
      indexes: [{ columns: ['user_id'] }],
      keys: [{ columns: ['parent'] }],
    });
    expect(saved.edges).toMatchObject([{ startHead: 'one', keys: [{ columns: ['user_id'], onDelete: 'cascade' }] }]);
    expect(editColumns(saved, 'o')[2].references).toEqual({ table: 'o', column: 'id' });
  });

  it('follows renamed columns', () => {
    const renamed = editColumns(saved, 'o').map(c => (c.name === 'id' ? { ...c, name: 'number' } : c));
    const next = writeTable(saved, 'o', 'orders', renamed, { checks: [], indexes: [{ columns: ['id'] }] });
    expect(next.nodes[1].table).toMatchObject({
      indexes: [{ columns: ['number'] }],
      keys: [{ columns: ['parent'] }],
    });
  });

  it('draws a key to itself as a loop, and required columns with a mark', () => {
    const { svg } = diagramSvg({ nodes: [orders], edges: [] });
    expect(svg).toContain('H-20V41H0');
    expect(svg).toContain('<title>Required</title>');
  });
});
