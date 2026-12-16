export const nodeWidth = 224;
export const nodeHeight = 68;
const columnGap = 88;
const rowGap = 20;
const margin = 16;

export interface LayoutNode {
  id: string;
}

export interface LayoutEdge {
  from: string;
  to: string;
}

export interface PlacedNode {
  id: string;
  x: number;
  y: number;
  layer: number;
}

export interface PlacedEdge {
  from: string;
  to: string;
  /** an SVG path from the right side of the blocker to the left side of what it blocks */
  path: string;
  /** set on an edge that runs against the flow, which closes a cycle */
  back: boolean;
}

export interface GraphLayout {
  nodes: PlacedNode[];
  edges: PlacedEdge[];
  width: number;
  height: number;
}

/** the edges of a depth first search that return to an item still being searched, which are the ones that close cycles */
function backEdges(ids: string[], next: Map<string, string[]>): Set<string> {
  const state = new Map<string, 1 | 2>();
  const back = new Set<string>();

  // iterative, as a long chain would overflow the call stack
  for (const start of ids) {
    if (state.has(start)) {
      continue;
    }
    const stack: { id: string; index: number }[] = [{ id: start, index: 0 }];
    state.set(start, 1);
    while (stack.length) {
      const top = stack[stack.length - 1];
      const targets = next.get(top.id) ?? [];
      if (top.index >= targets.length) {
        state.set(top.id, 2);
        stack.pop();
        continue;
      }
      const to = targets[top.index++];
      if (state.get(to) === 1) {
        back.add(`${top.id}>${to}`);
      } else if (!state.has(to)) {
        state.set(to, 1);
        stack.push({ id: to, index: 0 });
      }
    }
  }

  return back;
}

/**
 * Places items in columns by how far down a chain they are, blockers to the left of what they block. Items in a
 * column are ordered by where their neighbours sit, which keeps the lines from crossing much.
 */
export function layoutGraph(nodes: LayoutNode[], edges: LayoutEdge[]): GraphLayout {
  const ids = nodes.map(node => node.id);
  const known = new Set(ids);
  const kept = edges.filter(edge => known.has(edge.from) && known.has(edge.to) && edge.from !== edge.to);

  const next = new Map<string, string[]>();
  for (const edge of kept) {
    next.set(edge.from, [...(next.get(edge.from) ?? []), edge.to]);
  }
  const back = backEdges(ids, next);
  const flow = kept.filter(edge => !back.has(`${edge.from}>${edge.to}`));

  // longest chain to each item over the edges that run with the flow, which can't loop
  const incoming = new Map<string, string[]>();
  const waiting = new Map<string, number>(ids.map(id => [id, 0]));
  const outgoing = new Map<string, string[]>();
  for (const edge of flow) {
    incoming.set(edge.to, [...(incoming.get(edge.to) ?? []), edge.from]);
    outgoing.set(edge.from, [...(outgoing.get(edge.from) ?? []), edge.to]);
    waiting.set(edge.to, (waiting.get(edge.to) ?? 0) + 1);
  }
  const layerOf = new Map<string, number>(ids.map(id => [id, 0]));
  const ready = ids.filter(id => waiting.get(id) === 0);
  while (ready.length) {
    const id = ready.shift() as string;
    for (const to of outgoing.get(id) ?? []) {
      layerOf.set(to, Math.max(layerOf.get(to) ?? 0, (layerOf.get(id) ?? 0) + 1));
      waiting.set(to, (waiting.get(to) ?? 0) - 1);
      if (waiting.get(to) === 0) {
        ready.push(to);
      }
    }
  }

  const layerCount = Math.max(0, ...ids.map(id => layerOf.get(id) ?? 0)) + 1;
  const columns: string[][] = Array.from({ length: layerCount }, () => []);
  for (const id of ids) {
    columns[layerOf.get(id) ?? 0].push(id);
  }

  // a few sweeps either way, each column ordered by the average row of its neighbours in the one before
  const row = new Map<string, number>();
  columns.forEach(column => column.forEach((id, index) => row.set(id, index)));
  const sweep = (order: number[], neighbours: Map<string, string[]>) => {
    for (const layer of order) {
      const rank = new Map<string, number>();
      for (const id of columns[layer]) {
        const around = neighbours.get(id) ?? [];
        rank.set(
          id,
          around.length ? around.reduce((sum, other) => sum + (row.get(other) ?? 0), 0) / around.length : row.get(id)!,
        );
      }
      columns[layer].sort((a, b) => rank.get(a)! - rank.get(b)! || row.get(a)! - row.get(b)!);
      columns[layer].forEach((id, index) => row.set(id, index));
    }
  };
  const forward = Array.from({ length: layerCount - 1 }, (_, index) => index + 1);
  for (let pass = 0; pass < 4; pass++) {
    sweep(forward, incoming);
    sweep(
      [...forward].reverse().map(layer => layer - 1),
      outgoing,
    );
  }

  const placed = new Map<string, PlacedNode>();
  columns.forEach((column, layer) =>
    column.forEach((id, index) =>
      placed.set(id, {
        id,
        layer,
        x: margin + layer * (nodeWidth + columnGap),
        y: margin + index * (nodeHeight + rowGap),
      }),
    ),
  );

  const placedEdges = kept.map(edge => {
    const from = placed.get(edge.from)!;
    const to = placed.get(edge.to)!;
    const isBack = back.has(`${edge.from}>${edge.to}`);
    const startX = from.x + nodeWidth;
    const startY = from.y + nodeHeight / 2;
    const endX = to.x;
    const endY = to.y + nodeHeight / 2;
    const reach = Math.max(40, Math.abs(endX - startX) / 2);

    return {
      from: edge.from,
      to: edge.to,
      back: isBack,
      path: `M ${startX} ${startY} C ${startX + reach} ${startY}, ${endX - reach} ${endY}, ${endX} ${endY}`,
    };
  });

  const tallest = Math.max(0, ...columns.map(column => column.length));

  return {
    nodes: [...placed.values()],
    edges: placedEdges,
    width: margin * 2 + layerCount * nodeWidth + (layerCount - 1) * columnGap,
    height: margin * 2 + tallest * nodeHeight + Math.max(0, tallest - 1) * rowGap,
  };
}
