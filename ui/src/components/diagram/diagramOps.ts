// The changes made to a diagram, which people working on it together send one another. The API applies them the same
// way, in thunderdome/diagram_ops.go.
import type { DiagramData, DiagramOp } from '../../types/diagram';

export interface DiagramState {
  name: string;
  data: DiagramData;
}

type Item = { id: string };

const same = (a: unknown, b: unknown) => a === b || JSON.stringify(a) === JSON.stringify(b);

function insert<T>(items: T[], item: T, at?: number): T[] {
  if (at === undefined || at < 0 || at > items.length) return [...items, item];

  return [...items.slice(0, at), item, ...items.slice(at)];
}

function set<T extends Item>(items: T[], id: string, fields: Record<string, unknown>): T[] {
  return items.map(item => {
    if (item.id !== id) return item;
    const next = { ...item } as Record<string, unknown>;
    for (const [key, value] of Object.entries(fields)) {
      if (value === null) delete next[key];
      else next[key] = value;
    }

    return next as T;
  });
}

/** the diagram with the changes made. What was removed since is passed over, as are connectors left without a shape. */
export function applyOps(state: DiagramState, ops: DiagramOp[]): DiagramState {
  let { name } = state;
  let { nodes, edges } = state.data;
  const canvas: Record<string, unknown> = {};
  const remove = (id: string) => {
    nodes = nodes.filter(node => node.id !== id);
    edges = edges.filter(edge => edge.id !== id);
  };

  for (const op of ops) {
    if (op.op === 'add' && op.node) {
      remove(op.node.id);
      nodes = insert(nodes, op.node, op.at);
    } else if (op.op === 'add' && op.edge) {
      remove(op.edge.id);
      edges = insert(edges, op.edge, op.at);
    } else if (op.op === 'set') {
      nodes = set(nodes, op.id, op.fields);
      edges = set(edges, op.id, op.fields);
    } else if (op.op === 'remove') {
      remove(op.id);
    } else if (op.op === 'order') {
      // those named take the places they hold between them, in the order given
      const rank = new Map(op.ids.map((id, i) => [id, i]));
      const named = nodes.filter(node => rank.has(node.id)).sort((a, b) => rank.get(a.id)! - rank.get(b.id)!);
      let next = 0;
      nodes = nodes.map(node => (rank.has(node.id) ? named[next++] : node));
    } else if (op.op === 'canvas') {
      Object.assign(canvas, op.fields);
    } else if (op.op === 'name') {
      name = op.name;
    }
  }

  const shapes = new Set(nodes.map(node => node.id));
  if (edges.some(edge => !shapes.has(edge.from) || !shapes.has(edge.to))) {
    edges = edges.filter(edge => shapes.has(edge.from) && shapes.has(edge.to));
  }

  const data: Record<string, unknown> = { ...state.data, ...canvas, nodes, edges };
  // the default is left out, as the API leaves it
  for (const key of Object.keys(canvas)) if (!data[key]) delete data[key];

  return { name, data: data as unknown as DiagramData };
}

function fieldsChanged(before: object, after: object) {
  const was = before as Record<string, unknown>;
  const is = after as Record<string, unknown>;
  const fields: Record<string, unknown> = {};
  for (const key of new Set([...Object.keys(was), ...Object.keys(is)])) {
    if (!same(was[key], is[key])) fields[key] = is[key] ?? null;
  }

  return fields;
}

function diffItems<T extends Item>(before: T[], after: T[], kind: 'node' | 'edge'): DiagramOp[] {
  const was = new Map(before.map(item => [item.id, item]));
  const is = new Set(after.map(item => item.id));
  const ops: DiagramOp[] = before.filter(item => !is.has(item.id)).map(item => ({ op: 'remove', id: item.id }));
  after.forEach((item, at) => {
    const old = was.get(item.id);
    if (!old) {
      ops.push({ op: 'add', [kind]: item, at });
    } else if (old !== item) {
      const fields = fieldsChanged(old, item);
      if (Object.keys(fields).length) ops.push({ op: 'set', id: item.id, fields });
    }
  });

  return ops;
}

/** the changes that turn one drawing into another, only what differs, so as not to undo what others change meanwhile */
export function diffData(before: DiagramData, after: DiagramData): DiagramOp[] {
  const ops = [...diffItems(before.nodes, after.nodes, 'node'), ...diffItems(before.edges, after.edges, 'edge')];
  const kept = new Set(after.nodes.map(node => node.id));
  const had = new Set(before.nodes.map(node => node.id));
  const was = before.nodes.filter(node => kept.has(node.id)).map(node => node.id);
  const is = after.nodes.filter(node => had.has(node.id)).map(node => node.id);
  if (!same(was, is)) ops.push({ op: 'order', ids: is });

  return ops;
}
