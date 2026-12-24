// Changes to a diagram. Each gives a new diagram and leaves the one it was given as it was, which is what undo needs.
import { defaultSize, isContainer } from './diagramRender';
import type { DiagramData, DiagramNode, DiagramNodeType, DiagramSide } from '../../types/diagram';

export const GRID = 10;
export const snap = (value: number) => Math.round(value / GRID) * GRID;

export const newId = () => crypto.getRandomValues(new Uint32Array(2)).reduce((id, part) => id + part.toString(36), '');

export function addNode(data: DiagramData, type: DiagramNodeType, cx: number, cy: number, text: string) {
  const [w, h] = defaultSize(type);
  const node: DiagramNode = {
    id: newId(),
    type,
    x: snap(cx - w / 2),
    y: snap(cy - h / 2),
    w,
    h,
    text,
    color: 'default',
  };
  // a new shape must not land squarely on another
  while (data.nodes.some(other => other.x === node.x && other.y === node.y)) {
    node.x += GRID * 2;
    node.y += GRID * 2;
  }

  return { data: { ...data, nodes: [...data.nodes, node] }, id: node.id };
}

export function connect(
  data: DiagramData,
  from: string,
  to: string,
  sides: { fromSide?: DiagramSide; toSide?: DiagramSide } = {},
) {
  // the same two can be joined again by other sides
  const taken = data.edges.some(
    edge => edge.from === from && edge.to === to && edge.fromSide === sides.fromSide && edge.toSide === sides.toSide,
  );
  if (from === to || taken) {
    return { data, id: null };
  }
  const id = newId();

  return {
    data: {
      ...data,
      edges: [
        ...data.edges,
        {
          id,
          from,
          to,
          text: '',
          route: 'elbow' as const,
          arrows: 'end' as const,
          dashed: false,
          ...(sides.fromSide && { fromSide: sides.fromSide }),
          ...(sides.toSide && { toSide: sides.toSide }),
        },
      ],
    },
    id,
  };
}

/** the selection with the rest of any group a selected shape is in */
export function withGroups(data: DiagramData, selected: ReadonlySet<string>): Set<string> {
  const groups = new Set(data.nodes.filter(node => node.group && selected.has(node.id)).map(node => node.group));

  return new Set([
    ...selected,
    ...data.nodes.filter(node => node.group && groups.has(node.group)).map(node => node.id),
  ]);
}

/** makes the selected shapes one group, or takes them out of theirs */
export function setGroup(data: DiagramData, ids: ReadonlySet<string>, group: string | undefined): DiagramData {
  return {
    ...data,
    nodes: data.nodes.map(node => {
      if (!ids.has(node.id) || node.group === group) return node;
      const { group: _, ...rest } = node;

      return group ? { ...rest, group } : rest;
    }),
  };
}

/** the shapes that move together with those selected: their groups, and what lies wholly within a selected container */
export function movingWith(data: DiagramData, selected: ReadonlySet<string>): Set<string> {
  const chosen = withGroups(data, selected);
  const moving = new Set(data.nodes.filter(node => chosen.has(node.id)).map(node => node.id));
  for (const group of data.nodes.filter(node => isContainer(node.type) && chosen.has(node.id))) {
    for (const node of data.nodes) {
      if (
        node.x >= group.x &&
        node.y >= group.y &&
        node.x + node.w <= group.x + group.w &&
        node.y + node.h <= group.y + group.h
      ) {
        moving.add(node.id);
      }
    }
  }

  return moving;
}

export const move = (data: DiagramData, ids: ReadonlySet<string>, dx: number, dy: number): DiagramData => ({
  nodes: data.nodes.map(node => (ids.has(node.id) ? { ...node, x: node.x + dx, y: node.y + dy } : node)),
  // a connector between two that move takes its bends with it
  edges: data.edges.map(edge =>
    edge.points && ids.has(edge.from) && ids.has(edge.to)
      ? { ...edge, points: edge.points.map(p => ({ x: p.x + dx, y: p.y + dy })) }
      : edge,
  ),
});

export interface Box {
  x: number;
  y: number;
  w: number;
  h: number;
}

export function boxOf(nodes: Box[]): Box {
  const x = Math.min(...nodes.map(n => n.x));
  const y = Math.min(...nodes.map(n => n.y));

  return { x, y, w: Math.max(...nodes.map(n => n.x + n.w)) - x, h: Math.max(...nodes.map(n => n.y + n.h)) - y };
}

/** the selected shapes as what is lined up: each group as one, and each other shape */
export function units(data: DiagramData, ids: ReadonlySet<string>) {
  const found = new Map<string, DiagramNode[]>();
  for (const node of data.nodes.filter(n => ids.has(n.id))) {
    const key = node.group ?? node.id;
    found.set(key, [...(found.get(key) ?? []), node]);
  }

  return [...found.values()].map(nodes => ({ nodes, box: boxOf(nodes) }));
}

export type Alignment = 'left' | 'center' | 'right' | 'top' | 'middle' | 'bottom';

// each unit moved by what its place calls for, its containers' contents going with it
function shift(data: DiagramData, moves: { nodes: DiagramNode[]; dx: number; dy: number }[]) {
  return moves.reduce(
    (next, { nodes, dx, dy }) =>
      dx || dy ? move(next, movingWith(data, new Set(nodes.map(n => n.id))), dx, dy) : next,
    data,
  );
}

export function align(data: DiagramData, ids: ReadonlySet<string>, to: Alignment): DiagramData {
  const chosen = units(data, ids);
  if (chosen.length < 2) return data;
  const all = boxOf(chosen.map(unit => unit.box));

  return shift(
    data,
    chosen.map(({ nodes, box }) => ({
      nodes,
      dx:
        to === 'left'
          ? all.x - box.x
          : to === 'right'
            ? all.x + all.w - box.x - box.w
            : to === 'center'
              ? Math.round(all.x + all.w / 2 - box.x - box.w / 2)
              : 0,
      dy:
        to === 'top'
          ? all.y - box.y
          : to === 'bottom'
            ? all.y + all.h - box.y - box.h
            : to === 'middle'
              ? Math.round(all.y + all.h / 2 - box.y - box.h / 2)
              : 0,
    })),
  );
}

/** spaces the shapes evenly between the outermost two */
export function distribute(data: DiagramData, ids: ReadonlySet<string>, axis: 'x' | 'y'): DiagramData {
  const size = axis === 'x' ? 'w' : 'h';
  const chosen = units(data, ids).sort((a, b) => a.box[axis] - b.box[axis]);
  if (chosen.length < 3) return data;
  const all = boxOf(chosen.map(unit => unit.box));
  const gap = (all[size] - chosen.reduce((sum, unit) => sum + unit.box[size], 0)) / (chosen.length - 1);
  let at = all[axis];

  return shift(
    data,
    chosen.map(({ nodes, box }) => {
      const by = Math.round(at - box[axis]);
      at += box[size] + gap;

      return { nodes, dx: axis === 'x' ? by : 0, dy: axis === 'y' ? by : 0 };
    }),
  );
}

export interface Guide {
  axis: 'x' | 'y';
  at: number;
}

/** nudges a move so that the moving box lines up with a still shape's edge or middle, and says where they line up */
export function snapToShapes(data: DiagramData, moving: ReadonlySet<string>, dx: number, dy: number, within = 6) {
  const movers = data.nodes.filter(node => moving.has(node.id));
  const guides: Guide[] = [];
  if (!movers.length) return { dx, dy, guides };
  const box = boxOf(movers);
  const others = data.nodes.filter(node => !moving.has(node.id));
  const by = { x: dx, y: dy };
  for (const axis of ['x', 'y'] as const) {
    const size = axis === 'x' ? 'w' : 'h';
    const lines = (b: Box) => [b[axis], b[axis] + b[size] / 2, b[axis] + b[size]];
    let best: { off: number; at: number } | null = null;
    for (const other of others) {
      for (const at of lines(other)) {
        for (const mine of lines(box)) {
          const off = at - (mine + by[axis]);
          if (Math.abs(off) <= within && (!best || Math.abs(off) < Math.abs(best.off))) best = { off, at };
        }
      }
    }
    if (best) {
      by[axis] += best.off;
      guides.push({ axis, at: best.at });
    }
  }

  return { dx: by.x, dy: by.y, guides };
}

/** the number after the last step used */
export const nextStep = (data: DiagramData) => Math.max(0, ...data.nodes.map(node => node.step ?? 0)) + 1;

/** which sides of a shape a handle moves: -1 the left or top, 1 the right or bottom, 0 neither */
export interface Handle {
  x: -1 | 0 | 1;
  y: -1 | 0 | 1;
}

export const handles: Handle[] = [
  { x: -1, y: -1 },
  { x: 0, y: -1 },
  { x: 1, y: -1 },
  { x: 1, y: 0 },
  { x: 1, y: 1 },
  { x: 0, y: 1 },
  { x: -1, y: 1 },
  { x: -1, y: 0 },
];

/** the shape with a handle dragged by so much, the opposite side staying where it is */
export function resize(node: DiagramNode, handle: Handle, dx: number, dy: number): DiagramNode {
  const w = handle.x ? Math.max(GRID * 4, snap(node.w + handle.x * dx)) : node.w;
  const h = handle.y ? Math.max(GRID * 3, snap(node.h + handle.y * dy)) : node.h;

  return {
    ...node,
    w,
    h,
    x: handle.x < 0 ? node.x + node.w - w : node.x,
    y: handle.y < 0 ? node.y + node.h - h : node.y,
  };
}

/** removes what is selected, and the connectors of the shapes among it */
export const remove = (data: DiagramData, ids: ReadonlySet<string>): DiagramData => ({
  nodes: data.nodes.filter(node => !ids.has(node.id)),
  edges: data.edges.filter(edge => !ids.has(edge.id) && !ids.has(edge.from) && !ids.has(edge.to)),
});

/** what a copy of the selection holds: the shapes, and the connectors between two of them */
/** those of the ids that aren't locked */
export function unlocked(data: DiagramData, ids: ReadonlySet<string>): Set<string> {
  const free = new Set(ids);
  for (const item of [...data.nodes, ...data.edges]) if (item.locked) free.delete(item.id);

  return free;
}

/** those of the ids that can be deleted: not locked, nor a shape that would take a locked connector with it */
export function deletable(data: DiagramData, ids: ReadonlySet<string>): Set<string> {
  const free = unlocked(data, ids);
  for (const edge of data.edges) {
    if (!edge.locked) continue;
    free.delete(edge.from);
    free.delete(edge.to);
  }

  return free;
}

/** a change with what it would do to anything locked left out. Unlocking is let through. */
export function keepLocked(before: DiagramData, after: DiagramData): DiagramData {
  const keep = <T extends { id: string; locked?: boolean }>(was: T[], is: T[], needed: ReadonlySet<string>) => {
    const held = new Map(was.filter(item => item.locked || needed.has(item.id)).map(item => [item.id, item]));
    if (!held.size) return is;
    const next = is.map(item => {
      const old = held.get(item.id);

      return old?.locked && item.locked ? old : item;
    });
    // what was removed goes back where it was
    const present = new Set(is.map(item => item.id));
    was.forEach((item, at) => {
      if (held.has(item.id) && !present.has(item.id)) next.splice(at, 0, item);
    });

    return next;
  };
  const ends = new Set(before.edges.filter(edge => edge.locked).flatMap(edge => [edge.from, edge.to]));

  return { nodes: keep(before.nodes, after.nodes, ends), edges: keep(before.edges, after.edges, new Set()) };
}

export function copyOf(data: DiagramData, ids: ReadonlySet<string>): DiagramData {
  const nodes = data.nodes.filter(node => ids.has(node.id));
  const copied = new Set(nodes.map(node => node.id));

  return { nodes, edges: data.edges.filter(edge => copied.has(edge.from) && copied.has(edge.to)) };
}

export function paste(data: DiagramData, copied: DiagramData, offset = GRID * 2) {
  const ids = new Map(copied.nodes.map(node => [node.id, newId()]));
  // a pasted group is one of its own
  const groups = new Map(copied.nodes.map(node => [node.group, newId()]));
  // a copy is free to be worked on
  const nodes = copied.nodes.map(({ locked: _, ...node }) => ({
    ...node,
    id: ids.get(node.id)!,
    x: node.x + offset,
    y: node.y + offset,
    ...(node.group && { group: groups.get(node.group) }),
  }));
  const edges = copied.edges.map(({ locked: _, ...edge }) => ({
    ...edge,
    id: newId(),
    from: ids.get(edge.from)!,
    to: ids.get(edge.to)!,
    ...(edge.points && { points: edge.points.map(p => ({ x: p.x + offset, y: p.y + offset })) }),
  }));

  return {
    data: { nodes: [...data.nodes, ...nodes], edges: [...data.edges, ...edges] },
    ids: nodes.map(node => node.id),
  };
}

/** puts the selected shapes over, or under, the rest */
export function restack(data: DiagramData, ids: ReadonlySet<string>, to: 'front' | 'back'): DiagramData {
  const chosen = data.nodes.filter(node => ids.has(node.id));
  const rest = data.nodes.filter(node => !ids.has(node.id));

  return { ...data, nodes: to === 'front' ? [...rest, ...chosen] : [...chosen, ...rest] };
}
