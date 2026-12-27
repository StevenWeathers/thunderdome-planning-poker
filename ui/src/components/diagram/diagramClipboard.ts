// Shapes copied from a diagram are written to the clipboard as text, so that they can be pasted into another diagram,
// project or tab. What is read back may have been written by anyone, so only what a diagram can hold is taken from it.
import { nodeColors, shapeGroups } from './diagramRender';
import type { DiagramData, DiagramEdge, DiagramNode, DiagramKey, DiagramTableDetail } from '../../types/diagram';

const MARK = 'thunderdomeDiagram';
const VERSION = 1;
export const MAX_NODES = 500;
export const MAX_EDGES = 1000;
const MAX_TEXT = 2000;
const MAX_NAME = 200;
const MAX_POINTS = 20;
const MAX_KEYS = 32;
const MAX_COORDINATE = 100000;

/** the diagram shapes were copied from, which says which of their links still hold */
export interface ClipOrigin {
  /** the API path of what owns it */
  owner: string;
  diagramId: string;
}

export interface Clip extends ClipOrigin {
  data: DiagramData;
}

export const clipText = (data: DiagramData, origin: ClipOrigin) =>
  JSON.stringify({ [MARK]: VERSION, ...origin, ...data });

const nodeTypes: readonly unknown[] = [...shapeGroups.flatMap(group => group.types), 'image'];
export const isImageId = (value: unknown): value is string =>
  typeof value === 'string' && /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/.test(value);
const colors: readonly unknown[] = nodeColors;
const sides: readonly unknown[] = ['top', 'right', 'bottom', 'left'];
const heads: readonly unknown[] = [
  ...['none', 'arrow', 'open', 'triangle', 'diamond', 'diamondFilled'],
  ...['one', 'many', 'oneOrMany', 'zeroOrOne', 'zeroOrMany'],
];
const linkTypes: readonly unknown[] = ['workItem', 'service', 'diagram'];

type Loose = Record<string, unknown>;

const isObject = (value: unknown): value is Loose => typeof value === 'object' && value !== null;
const isText = (value: unknown, most: number): value is string =>
  typeof value === 'string' && [...value].length <= most;
const isId = (value: unknown): value is string => typeof value === 'string' && !!value && value.length <= 40;
const within = (value: unknown, from = -MAX_COORDINATE): value is number =>
  typeof value === 'number' && value >= from && value <= MAX_COORDINATE;
const isSize = (value: unknown) => Number.isInteger(value) && (value as number) >= 8 && (value as number) <= 72;

/** adds the fields that are there and usable to what is being rebuilt, leaving out the rest */
function optional(to: object, from: Loose, checks: Record<string, (value: unknown) => boolean>) {
  for (const [key, usable] of Object.entries(checks)) {
    if (from[key] !== undefined && usable(from[key])) (to as Loose)[key] = from[key];
  }
}

const MAX_EXPRESSION = 500;
const actions: unknown[] = ['cascade', 'restrict', 'setNull', 'setDefault'];
const names = (list: unknown): list is string[] =>
  Array.isArray(list) && list.length <= MAX_KEYS && list.every(n => isText(n, MAX_NAME));

function readKeys(value: unknown): DiagramKey[] {
  if (!Array.isArray(value) || value.length > MAX_KEYS) return [];

  return value
    .filter(k => isObject(k) && names(k.columns))
    .map(({ columns, references, onDelete, onUpdate }) => ({
      columns,
      ...(names(references) && { references }),
      ...(actions.includes(onDelete) && { onDelete }),
      ...(actions.includes(onUpdate) && { onUpdate }),
    }));
}

function readTableDetail({ defaults, checks, indexes, keys }: Loose): DiagramTableDetail {
  const detail: DiagramTableDetail = {};
  if (isObject(defaults)) {
    const read = Object.entries(defaults).filter(
      ([column, sql]) => isText(column, MAX_NAME) && isText(sql, MAX_EXPRESSION),
    );
    if (read.length) detail.defaults = Object.fromEntries(read) as Record<string, string>;
  }
  if (Array.isArray(checks)) {
    const read = checks.filter((sql): sql is string => isText(sql, MAX_EXPRESSION)).slice(0, MAX_KEYS);
    if (read.length) detail.checks = read;
  }
  if (Array.isArray(indexes)) {
    const read = indexes
      .filter(i => isObject(i) && names(i.columns))
      .slice(0, MAX_KEYS)
      .map(({ columns, unique }) => ({ columns, ...(unique === true && { unique }) }));
    if (read.length) detail.indexes = read;
  }
  const own = readKeys(keys);
  if (own.length) detail.keys = own;

  return detail;
}

function readNode(value: unknown): DiagramNode | null {
  if (!isObject(value)) return null;
  const { id, type, x, y, w, h, text, color, link } = value;
  if (!isId(id) || !nodeTypes.includes(type) || !colors.includes(color) || !isText(text, MAX_TEXT)) return null;
  if (!within(x) || !within(y) || !within(w, 1) || !within(h, 1)) return null;
  const node = { id, type, x, y, w, h, text, color } as DiagramNode;
  optional(node, value, {
    fontSize: isSize,
    textColor: v => colors.includes(v),
    group: isId,
    image: isImageId,
    step: v => Number.isInteger(v) && (v as number) > 0 && (v as number) <= 999,
    caption: v => isText(v, MAX_NAME),
    tech: v => isText(v, MAX_NAME),
  });
  if (isObject(value.table)) {
    const table = readTableDetail(value.table);
    if (Object.keys(table).length) node.table = table;
  }
  if (isObject(link) && linkTypes.includes(link.type) && isId(link.id) && isText(link.label, MAX_NAME)) {
    node.link = { type: link.type, id: link.id, label: link.label } as DiagramNode['link'];
  }

  return node;
}

function readEdge(value: unknown): DiagramEdge | null {
  if (!isObject(value)) return null;
  const { id, from, to, text, route, arrows, dashed, points } = value;
  if (!isId(id) || !isId(from) || !isId(to) || from === to || !isText(text, MAX_TEXT)) return null;
  if ((route !== 'straight' && route !== 'elbow') || (arrows !== 'none' && arrows !== 'end' && arrows !== 'both')) {
    return null;
  }
  const edge: DiagramEdge = { id, from, to, text, route, arrows, dashed: dashed === true };
  optional(edge, value, {
    tech: v => isText(v, MAX_NAME),
    color: v => colors.includes(v),
    fontSize: isSize,
    textColor: v => colors.includes(v),
    fromSide: v => sides.includes(v),
    toSide: v => sides.includes(v),
    startHead: v => heads.includes(v),
    endHead: v => heads.includes(v),
  });
  const keys = readKeys(value.keys);
  if (keys.length) edge.keys = keys;
  if (Array.isArray(points) && points.length <= MAX_POINTS) {
    const bends = points.filter(p => isObject(p) && within(p.x) && within(p.y)).map(({ x, y }) => ({ x, y }));
    if (bends.length) edge.points = bends;
  }

  return edge;
}

/** what was copied from a diagram, or null when the text is anything else */
export function readClip(text: string): Clip | null {
  let found: unknown;
  try {
    found = JSON.parse(text);
  } catch {
    return null;
  }
  if (!isObject(found) || found[MARK] !== VERSION) return null;
  const { owner, diagramId, nodes, edges } = found;
  if (!Array.isArray(nodes) || !Array.isArray(edges) || !nodes.length) return null;
  if (nodes.length > MAX_NODES || edges.length > MAX_EDGES) return null;

  const shapes = nodes.map(readNode);
  if (shapes.some(node => !node)) return null;
  const ids = new Set(shapes.map(node => node!.id));
  if (ids.size !== shapes.length) return null;

  return {
    owner: String(owner ?? ''),
    diagramId: String(diagramId ?? ''),
    data: {
      nodes: shapes as DiagramNode[],
      edges: edges
        .map(readEdge)
        .filter((edge): edge is DiagramEdge => !!edge && ids.has(edge.from) && ids.has(edge.to)),
    },
  };
}

/** what of the copied shapes can be pasted here: links of another owner's diagram go, as do ones to the diagram itself */
export function pasteable(clip: Clip, here: ClipOrigin): DiagramData {
  return {
    edges: clip.data.edges,
    nodes: clip.data.nodes.map(node => {
      const elsewhere = clip.owner !== here.owner;
      const toItself = node.link?.type === 'diagram' && node.link.id === here.diagramId;
      if (!node.link || (!elsewhere && !toItself)) return node;
      const { link: _, ...rest } = node;

      return rest;
    }),
  };
}
