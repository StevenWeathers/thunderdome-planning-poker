// Changes to a diagram. Each gives a new diagram and leaves the one it was given as it was, which is what undo needs.
import { defaultSize } from './diagramRender';
import type { DiagramData, DiagramNode, DiagramNodeType } from '../../types/diagram';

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

export function connect(data: DiagramData, from: string, to: string) {
  if (from === to || data.edges.some(edge => edge.from === from && edge.to === to)) {
    return { data, id: null };
  }
  const id = newId();

  return {
    data: {
      ...data,
      edges: [
        ...data.edges,
        { id, from, to, text: '', route: 'elbow' as const, arrows: 'end' as const, dashed: false },
      ],
    },
    id,
  };
}

/** the shapes that move together with those selected: what lies wholly within a selected group goes with it */
export function movingWith(data: DiagramData, selected: ReadonlySet<string>): Set<string> {
  const moving = new Set(data.nodes.filter(node => selected.has(node.id)).map(node => node.id));
  for (const group of data.nodes.filter(node => node.type === 'group' && selected.has(node.id))) {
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
  ...data,
  nodes: data.nodes.map(node => (ids.has(node.id) ? { ...node, x: node.x + dx, y: node.y + dy } : node)),
});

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
export function copyOf(data: DiagramData, ids: ReadonlySet<string>): DiagramData {
  const nodes = data.nodes.filter(node => ids.has(node.id));
  const copied = new Set(nodes.map(node => node.id));

  return { nodes, edges: data.edges.filter(edge => copied.has(edge.from) && copied.has(edge.to)) };
}

export function paste(data: DiagramData, copied: DiagramData, offset = GRID * 2) {
  const ids = new Map(copied.nodes.map(node => [node.id, newId()]));
  const nodes = copied.nodes.map(node => ({ ...node, id: ids.get(node.id)!, x: node.x + offset, y: node.y + offset }));
  const edges = copied.edges.map(edge => ({ ...edge, id: newId(), from: ids.get(edge.from)!, to: ids.get(edge.to)! }));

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
