// The elements of a board and the geometry on them. Every element has an angle, so that
// rotation is part of the stored form from the start. Elements are never changed in place: a change makes a new object,
// which is what undo and the render cache rely on.

import { across, elbowRoute, sidePoint, squared } from './sketchRoute';
import type { DiagramColor } from '../../types/diagram';

export const KINDS = ['rect', 'ellipse', 'diamond', 'frame', 'note', 'text', 'draw', 'line', 'arrow', 'image'] as const;
export type SketchKind = (typeof KINDS)[number];
/** how sloppily a shape or line is drawn */
export type SketchStyle = 'clean' | 'sketchy' | 'cartoon';
export const ARROW_HEADS = [
  'arrow',
  'triangle',
  'triangle_outline',
  'circle',
  'circle_outline',
  'diamond',
  'diamond_outline',
  'bar',
] as const;
export type ArrowHead = (typeof ARROW_HEADS)[number];

export interface Point {
  x: number;
  y: number;
}

export interface SketchElement {
  id: string;
  type: SketchKind;
  /** the top left before rotation. For a line or an arrow, its start */
  x: number;
  y: number;
  /** for a line or an arrow, the offset of its end from its start, which may be negative */
  w: number;
  h: number;
  /** radians, clockwise around the middle of the element */
  angle: number;
  /** orders elements from back to front */
  z: number;
  /** how a shape or line is drawn. A sticky note looks the same either way */
  style: SketchStyle;
  /** x, y offsets from x and y: all of a freehand stroke, or what a line or arrow goes through between its ends */
  points?: number[];
  /** one per point, only from a device that reports it */
  pressures?: number[];
  text?: string;
  /** how a line or arrow gets from end to end, left out when straight. Only arrows are elbowed */
  arrowType?: 'curved' | 'elbow';
  /** of an arrow, left out for none */
  startHead?: ArrowHead;
  /** of an arrow, left out for the usual arrow */
  endHead?: ArrowHead | 'none';
  /** the shapes an arrow's ends are attached to */
  from?: string;
  to?: string;
  /** elements that are selected and moved as one */
  group?: string;
  /** of the outline, words and pen, left out for the usual one */
  color?: DiagramColor;
  /** of the inside of a shape, left out to leave it clear */
  fill?: DiagramColor;
  /** not moved or changed until unlocked */
  locked?: boolean;
  /** 2 is bold and 3 extra bold, left out for thin */
  strokeWidth?: 2 | 3;
  /** of an outline or line, left out when solid */
  dash?: 'dashed' | 'dotted';
  /**
   * how a sticky note or text is written, each left out when as usual for its kind: size 16, and a note handwritten and
   * centered both ways, text in sans-serif from the start of the line
   */
  font?: 'hand' | 'sans' | 'serif' | 'mono';
  fontSize?: number;
  align?: 'start' | 'center' | 'end';
  valign?: 'top' | 'bottom';
  /** rounded corners, of a rectangle or diamond */
  round?: boolean;
  /** a percentage, left out when solid */
  opacity?: number;
  /** a web or mail address it opens, or the path of a page of the app */
  link?: string;
  /** what the thing of the app linked to was called when it was linked */
  linkLabel?: string;
  /** the ID of the picture an image element shows */
  image?: string;
}

/** as the API enforces them, see thunderdome/sketchboard.go */
export const MAX_ELEMENTS = 5000;
export const MAX_POINTS = 2000;
export const MAX_ARROW_POINTS = 100;
export const MAX_TEXT = 2000;
export const MAX_COORDINATE = 1_000_000;
export const MAX_LINK = 2000;

const UUID = '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}';
// the pages of the app an element may link to by path, see thunderdome/sketchboardlink.go
const APP_PATH = new RegExp(
  `^/(?:projects/${UUID}/(?:items|diagrams)/${UUID}|(?:team/${UUID}|organization/${UUID}(?:/department/${UUID})?)/services/${UUID}|sketchboards/${UUID})$`,
);
export const isAppLink = (link: string) => APP_PATH.test(link);

/** the address a link would open, taken as a web address when it names no kind, or nothing if it isn't safe to open */
export function linkFrom(text: string) {
  const typed = text.trim();
  if (!typed) return;
  if (isAppLink(typed)) return typed;
  const full = /^[a-z][a-z0-9+.-]*:(?!\d)/i.test(typed) ? typed : `https://${typed}`;
  try {
    const url = new URL(full);
    const safe = url.protocol === 'mailto:' ? url.pathname : ['http:', 'https:'].includes(url.protocol) && url.host;
    return safe && url.href.length <= MAX_LINK ? url.href : undefined;
  } catch {
    return;
  }
}

/** where a link goes from here: a page of the app is under the app's path */
export const linkHref = (link: string, prefix: string = '') => (link.startsWith('/') ? `${prefix}${link}` : link);

/** where the mark of an element's link is, at its top right */
export function linkMark(el: SketchElement, byId: Map<string, SketchElement>): Point {
  const box = bounds(el, byId);
  // clear of the corner, where the handle for resizing is
  return { x: box.x + box.w + 14, y: box.y - 14 };
}

type Layer = 'front' | 'back' | 'forward' | 'backward';

export const topZ = (elements: SketchElement[]) => elements.reduce((z, el) => Math.max(z, el.z), 0);

export function newId() {
  return Array.from(crypto.getRandomValues(new Uint8Array(6)), byte => byte.toString(16).padStart(2, '0')).join('');
}

/** a number from an element's ID, so its hand drawn lines are the same on every redraw and for every person */
export function seedOf(id: string) {
  let hash = 0;
  for (let i = 0; i < id.length; i++) hash = (Math.imul(hash, 31) + id.charCodeAt(i)) | 0;
  // rough.js takes a seed of nought to mean a new one each time
  return ((hash >>> 0) % 0x7ffffffe) + 1;
}

export function rotate(point: Point, around: Point, angle: number): Point {
  const cos = Math.cos(angle);
  const sin = Math.sin(angle);
  const dx = point.x - around.x;
  const dy = point.y - around.y;
  return { x: around.x + dx * cos - dy * sin, y: around.y + dx * sin + dy * cos };
}

export const center = (el: SketchElement): Point => ({ x: el.x + el.w / 2, y: el.y + el.h / 2 });

/** the corners as drawn, clockwise from the top left */
export function corners(el: SketchElement): Point[] {
  const c = center(el);
  return [
    { x: el.x, y: el.y },
    { x: el.x + el.w, y: el.y },
    { x: el.x + el.w, y: el.y + el.h },
    { x: el.x, y: el.y + el.h },
  ].map(p => rotate(p, c, el.angle));
}

export interface Box {
  x: number;
  y: number;
  w: number;
  h: number;
}

export function boxOf(points: Point[]): Box {
  let minX = Infinity;
  let minY = Infinity;
  let maxX = -Infinity;
  let maxY = -Infinity;
  for (const p of points) {
    minX = Math.min(minX, p.x);
    minY = Math.min(minY, p.y);
    maxX = Math.max(maxX, p.x);
    maxY = Math.max(maxY, p.y);
  }
  return { x: minX, y: minY, w: maxX - minX, h: maxY - minY };
}

export const overlaps = (a: Box, b: Box) =>
  a.x <= b.x + b.w && b.x <= a.x + a.w && a.y <= b.y + b.h && b.y <= a.y + a.h;

/** drawn from one end to the other */
export const isLinear = (el: SketchElement) => el.type === 'arrow' || el.type === 'line';

/** can be written on, and have arrows attached */
export const isShape = (el: SketchElement) => !isLinear(el) && el.type !== 'draw';

export const bottomZ = (elements: SketchElement[]) => elements.reduce((z, el) => Math.min(z, el.z), 0);

/** the chosen elements put in front of the rest or behind them, keeping their order among themselves */
export function restacked(elements: SketchElement[], chosen: ReadonlySet<string>, to: Layer) {
  if (to === 'forward' || to === 'backward') return stepped(elements, chosen, to === 'forward');
  const count = elements.filter(el => chosen.has(el.id)).length;
  let z = to === 'front' ? topZ(elements) : bottomZ(elements) - count - 1;
  return elements.map(el => (chosen.has(el.id) ? { ...el, z: ++z } : el)).sort((a, b) => a.z - b.z);
}

/**
 * moved past the next element that overlaps them, one way or the other, so a step is always one that can be seen. Only
 * the elements between trade places, keeping the z values they had among them.
 */
function stepped(elements: SketchElement[], chosen: ReadonlySet<string>, up: boolean) {
  const byId = new Map(elements.map(el => [el.id, el]));
  const moving = elements.filter(el => chosen.has(el.id));
  if (!moving.length) return elements;
  const boxes = moving.map(el => bounds(el, byId));
  const from = elements.indexOf(moving[up ? moving.length - 1 : 0]);
  let target = from;
  do target += up ? 1 : -1;
  while (
    elements[target] &&
    (chosen.has(elements[target].id) || !boxes.some(box => overlaps(box, bounds(elements[target], byId))))
  );
  if (!elements[target]) return elements;

  const first = up ? elements.indexOf(moving[0]) : target;
  const last = up ? target : elements.indexOf(moving[moving.length - 1]);
  const span = elements.slice(first, last + 1);
  const rest = span.filter(el => !chosen.has(el.id));
  const order = up ? [...rest, ...moving] : [...moving, ...rest];
  const zs = span.map(el => el.z);
  for (let i = 1; i < zs.length; i++) zs[i] = Math.max(zs[i], zs[i - 1] + 1);
  const next = order.map((el, i) => (el.z === zs[i] ? el : { ...el, z: zs[i] }));
  return [...elements.slice(0, first), ...next, ...elements.slice(last + 1)];
}

/** the elements lying wholly inside any of the chosen frames, which go where the frame goes */
export function framed(elements: SketchElement[], chosen: ReadonlySet<string>, byId: Map<string, SketchElement>) {
  const frames = elements.filter(el => el.type === 'frame' && chosen.has(el.id)).map(el => bounds(el, byId));
  if (!frames.length) return [];
  return elements
    .filter(el => {
      const b = bounds(el, byId);
      return frames.some(f => b.x >= f.x && b.y >= f.y && b.x + b.w <= f.x + f.w && b.y + b.h <= f.y + f.h);
    })
    .map(el => el.id);
}

/** where a line from the shape's middle towards a point leaves the shape, a little way out */
function edgeToward(el: SketchElement, target: Point, gap = 4): Point {
  const c = center(el);
  const local = rotate(target, c, -el.angle);
  const dx = local.x - c.x;
  const dy = local.y - c.y;
  if (dx === 0 && dy === 0) return c;
  const [halfW, halfH] = [el.w / 2 + gap, el.h / 2 + gap];
  const [nx, ny] = [Math.abs(dx) / halfW, Math.abs(dy) / halfH];
  const reach = el.type === 'ellipse' ? Math.hypot(nx, ny) : el.type === 'diamond' ? nx + ny : Math.max(nx, ny);
  // no further than the target, which may be inside the shape
  const scale = Math.min(1 / reach, 1);
  return rotate({ x: c.x + dx * scale, y: c.y + dy * scale }, c, el.angle);
}

const pairs = (points: number[] = []) =>
  Array.from({ length: points.length / 2 }, (_, i) => ({ x: points[2 * i], y: points[2 * i + 1] }));

/**
 * what a line or arrow goes from, through and to as drawn: its ends, which follow the shapes they are attached to, and
 * the points between, which stay where they are
 */
export function arrowPath(el: SketchElement, byId: Map<string, SketchElement>): Point[] {
  const from = el.from ? byId.get(el.from) : undefined;
  const to = el.to ? byId.get(el.to) : undefined;
  const c = center(el);
  const placed = (x: number, y: number) => rotate({ x: el.x + x, y: el.y + y }, c, el.angle);
  const start = placed(0, 0);
  const end = placed(el.w, el.h);
  const through = pairs(el.points).map(p => placed(p.x, p.y));

  if (el.arrowType !== 'elbow') {
    const towardStart = through[0] ?? (to ? center(to) : end);
    const towardEnd = through.at(-1) ?? (from ? center(from) : start);
    return [from ? edgeToward(from, towardStart) : start, ...through, to ? edgeToward(to, towardEnd) : end];
  }
  const fromBox = from && boxOf(corners(from));
  const toBox = to && boxOf(corners(to));
  if (!through.length) return elbowRoute(start, end, fromBox, toBox);
  // which way its first and last stretches were laid, to be kept so wherever the ends now are
  const first = across(start, through[0]);
  const last = across(through[through.length - 1], end);
  return squared(
    [
      fromBox ? sidePoint(fromBox, first, through[0]) : start,
      ...through,
      toBox ? sidePoint(toBox, last, through[through.length - 1]) : end,
    ],
    first,
    last,
  );
}

/** the two ends of an arrow as drawn */
export function arrowEnds(el: SketchElement, byId: Map<string, SketchElement>): [Point, Point] {
  const path = arrowPath(el, byId);
  return [path[0], path[path.length - 1]];
}

/** the curve through points, as the two that pull each stretch of it */
export function curveThrough(path: Point[]) {
  return path.slice(1).map((end, i) => {
    const start = path[i];
    const before = path[i - 1] ?? start;
    const after = path[i + 2] ?? end;
    return {
      start,
      pull: { x: start.x + (end.x - before.x) / 6, y: start.y + (end.y - before.y) / 6 },
      draw: { x: end.x - (after.x - start.x) / 6, y: end.y - (after.y - start.y) / 6 },
      end,
    };
  });
}

// points along each stretch of a curve, an even number so that its middle is one of them
const STEPS = 16;

/** the line as drawn, a curve as many short straight ones */
export function linePath(el: SketchElement, byId: Map<string, SketchElement>): Point[] {
  const path = arrowPath(el, byId);
  if (el.arrowType !== 'curved' || path.length < 3) return path;
  return [
    path[0],
    ...curveThrough(path).flatMap(({ start, pull, draw, end }) =>
      Array.from({ length: STEPS }, (_, i) => {
        if (i === STEPS - 1) return end;
        const t = (i + 1) / STEPS;
        const u = 1 - t;
        const at = (axis: 'x' | 'y') =>
          u * u * u * start[axis] + 3 * u * u * t * pull[axis] + 3 * u * t * t * draw[axis] + t * t * t * end[axis];
        return { x: at('x'), y: at('y') };
      }),
    ),
  ];
}

/** the middle of each stretch of a line, as drawn */
export function midpoints(el: SketchElement, byId: Map<string, SketchElement>): Point[] {
  const path = arrowPath(el, byId);
  if (el.arrowType === 'curved' && path.length > 2) {
    const drawn = linePath(el, byId);
    return path.slice(1).map((_, i) => drawn[i * STEPS + STEPS / 2]);
  }
  return path.slice(1).map((b, i) => ({ x: (path[i].x + b.x) / 2, y: (path[i].y + b.y) / 2 }));
}

/** a line or arrow laid along a path, unturned, with its attachments as they were */
export function withPath(el: SketchElement, path: Point[]): SketchElement {
  const [start, end] = [path[0], path[path.length - 1]];
  const through = path.slice(1, -1).flatMap(p => [p.x - start.x, p.y - start.y]);
  return {
    ...el,
    x: start.x,
    y: start.y,
    w: end.x - start.x,
    h: end.y - start.y,
    angle: 0,
    points: through.length ? through : undefined,
  };
}

export function bounds(el: SketchElement, byId: Map<string, SketchElement>): Box {
  return boxOf(isLinear(el) ? linePath(el, byId) : corners(el));
}

export function distanceToSegment(p: Point, a: Point, b: Point) {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const length = dx * dx + dy * dy;
  const t = length === 0 ? 0 : Math.max(0, Math.min(1, ((p.x - a.x) * dx + (p.y - a.y) * dy) / length));
  return Math.hypot(p.x - a.x - t * dx, p.y - a.y - t * dy);
}

export function hits(el: SketchElement, at: Point, byId: Map<string, SketchElement>, slack = 6): boolean {
  if (isLinear(el)) {
    const path = linePath(el, byId);
    return path.slice(1).some((b, i) => distanceToSegment(at, path[i], b) <= slack);
  }
  const local = rotate(at, center(el), -el.angle);
  const inside =
    local.x >= el.x - slack &&
    local.x <= el.x + el.w + slack &&
    local.y >= el.y - slack &&
    local.y <= el.y + el.h + slack;
  if (!inside) return false;
  const c = center(el);
  const [nx, ny] = [Math.abs(local.x - c.x) / (el.w / 2 + slack), Math.abs(local.y - c.y) / (el.h / 2 + slack)];
  if (el.type === 'ellipse') return Math.hypot(nx, ny) <= 1;
  if (el.type === 'diamond') return nx + ny <= 1;
  // a frame is taken hold of by its edge or its name, so what is inside can still be selected
  if (el.type === 'frame') {
    return (
      local.x <= el.x + slack ||
      local.x >= el.x + el.w - slack ||
      local.y <= el.y + Math.max(slack, 24) ||
      local.y >= el.y + el.h - slack
    );
  }
  if (el.type !== 'draw') return true;
  // a filled loop is taken hold of anywhere inside
  if (el.fill && isClosed(el) && within(local, outlineOf(el))) return true;
  const points = el.points ?? [];
  if (points.length === 2) return true;
  for (let i = 2; i < points.length; i += 2) {
    const a = { x: el.x + points[i - 2], y: el.y + points[i - 1] };
    const b = { x: el.x + points[i], y: el.y + points[i + 1] };
    if (distanceToSegment(local, a, b) <= slack) return true;
  }
  return false;
}

/** a pencil stroke that ends about where it began, which makes a loop that can be filled */
export function isClosed(el: SketchElement) {
  const points = el.points ?? [];
  if (el.type !== 'draw' || points.length < 6) return false;
  const gap = Math.hypot(points.at(-2)! - points[0], points.at(-1)! - points[1]);
  return gap <= Math.max(16, Math.hypot(el.w, el.h) * 0.1);
}

/** the points of a stroke, before it is turned */
function outlineOf(el: SketchElement): Point[] {
  const points = el.points ?? [];
  return Array.from({ length: points.length / 2 }, (_, i) => ({
    x: el.x + points[i * 2],
    y: el.y + points[i * 2 + 1],
  }));
}

/** whether a point is inside the loop through others */
export function within(at: Point, loop: Point[]) {
  let inside = false;
  for (let i = 0, j = loop.length - 1; i < loop.length; j = i++) {
    const [a, b] = [loop[i], loop[j]];
    if (a.y > at.y !== b.y > at.y && at.x < ((b.x - a.x) * (at.y - a.y)) / (b.y - a.y) + a.x) inside = !inside;
  }
  return inside;
}

/** whether filling would color it: a shape, a note's paper, or a stroke that makes a loop */
export const canFill = (el: SketchElement) => ['rect', 'ellipse', 'diamond', 'note'].includes(el.type) || isClosed(el);

/** the topmost element that filling at a point would color */
export function fillTarget(elements: SketchElement[], at: Point, byId: Map<string, SketchElement>) {
  return elements.findLast(el =>
    el.type === 'draw'
      ? isClosed(el) && within(rotate(at, center(el), -el.angle), outlineOf(el))
      : canFill(el) && hits(el, at, byId, 0),
  );
}

/** points around what is seen of an element, which for a round or pointed shape is not its box */
function extent(el: SketchElement, byId: Map<string, SketchElement>): Point[] {
  if (isLinear(el)) return linePath(el, byId);
  const c = center(el);
  const turn = (points: Point[]) => points.map(p => rotate(p, c, el.angle));
  if (el.type === 'draw') return turn(outlineOf(el));
  if (el.type === 'ellipse') {
    return turn(
      Array.from({ length: 12 }, (_, i) => ({
        x: c.x + (el.w / 2) * Math.cos((i * Math.PI) / 6),
        y: c.y + (el.h / 2) * Math.sin((i * Math.PI) / 6),
      })),
    );
  }
  if (el.type === 'diamond') {
    return turn([
      { x: c.x, y: el.y },
      { x: el.x + el.w, y: c.y },
      { x: c.x, y: el.y + el.h },
      { x: el.x, y: c.y },
    ]);
  }
  return corners(el);
}

/** the elements a freeform outline goes right around */
export function lassoed(elements: SketchElement[], loop: Point[], byId: Map<string, SketchElement>) {
  if (loop.length < 3) return [];
  return elements.filter(el => extent(el, byId).every(point => within(point, loop)));
}

/** the topmost element at a point */
export function hitTest(elements: SketchElement[], at: Point, byId: Map<string, SketchElement>, slack = 6) {
  for (let i = elements.length - 1; i >= 0; i--) {
    if (hits(elements[i], at, byId, slack)) return elements[i];
  }
  return undefined;
}

/** the points worth keeping, by Ramer-Douglas-Peucker: none dropped strays further than the tolerance */
export function simplify<T extends Point>(points: T[], tolerance: number): T[] {
  if (points.length < 3) return points;
  const end = points.length - 1;
  const keep = new Uint8Array(points.length);
  const spans: [number, number][] = [];
  // a stretch at a time, as the time a long zigzag takes whole grows with the square of its length. The stretches get
  // longer only so far that their ends alone never come to more than can be saved.
  const stretch = Math.max(256, Math.ceil(end / (MAX_POINTS / 4)));
  for (let first = 0; first < end; first += stretch) {
    const last = Math.min(first + stretch, end);
    keep[first] = keep[last] = 1;
    spans.push([first, last]);
  }
  while (spans.length) {
    const [first, last] = spans.pop()!;
    let furthest = 0;
    let index = -1;
    for (let i = first + 1; i < last; i++) {
      const d = distanceToSegment(points[i], points[first], points[last]);
      if (d > furthest) [furthest, index] = [d, i];
    }
    if (furthest > tolerance) {
      keep[index] = 1;
      spans.push([first, index], [index, last]);
    }
  }
  return points.filter((_, i) => keep[i]);
}

const round = (n: number) => Math.round(n * 10) / 10;

export function strokeElement(
  raw: (Point & { pressure?: number })[],
  style: SketchStyle,
  tolerance: number,
  id = newId(),
): SketchElement {
  // the stroke being drawn is shown with every point, which is quicker than looking for ones to drop
  let points = tolerance ? simplify(raw, tolerance) : raw;
  // a very long stroke loses detail until it is short enough to be saved
  for (let coarser = tolerance || 0.5; points.length > MAX_POINTS; coarser *= 2) points = simplify(raw, coarser);
  const box = boxOf(points);
  return {
    id,
    type: 'draw',
    x: round(box.x),
    y: round(box.y),
    w: round(box.w),
    h: round(box.h),
    angle: 0,
    z: 0,
    style,
    points: points.flatMap(p => [round(p.x - box.x), round(p.y - box.y)]),
    ...(points[0]?.pressure === undefined
      ? {}
      : { pressures: points.map(p => Math.round((p.pressure ?? 0.5) * 100) / 100) }),
  };
}

export function moved(el: SketchElement, dx: number, dy: number): SketchElement {
  return { ...el, x: el.x + dx, y: el.y + dy };
}

/** turned around a point, which for a single element is its middle and for several is the middle of them all */
export function turned(el: SketchElement, around: Point, by: number): SketchElement {
  // an elbow stays square: by quarter turns its bends go round with it, else its ends do and the way is found again
  if (el.arrowType === 'elbow') {
    const quarter = Math.abs(Math.sin(2 * by)) < 1e-6;
    const c = center(el);
    const path = [{ x: 0, y: 0 }, ...pairs(el.points), { x: el.w, y: el.h }].map(p =>
      rotate(rotate({ x: el.x + p.x, y: el.y + p.y }, c, el.angle), around, by),
    );
    return withPath(el, quarter ? path : [path[0], path[path.length - 1]]);
  }
  const from = center(el);
  const to = rotate(from, around, by);
  return { ...moved(el, to.x - from.x, to.y - from.y), angle: el.angle + by };
}

/**
 * resized by dragging one corner, given as which side of the middle it is on. The opposite corner stays where it is,
 * whatever the element's angle.
 */
export function resized(el: SketchElement, sx: -1 | 1, sy: -1 | 1, to: Point, min = 8): SketchElement {
  const c = center(el);
  const anchor = rotate({ x: c.x - (sx * el.w) / 2, y: c.y - (sy * el.h) / 2 }, c, el.angle);
  const local = rotate(to, anchor, -el.angle);
  let w = Math.max(min, (local.x - anchor.x) * sx);
  let h = Math.max(min, (local.y - anchor.y) * sy);
  // a picture keeps its shape
  if (el.type === 'image' && el.w && el.h) {
    const scale = Math.max(w / el.w, h / el.h);
    [w, h] = [el.w * scale, el.h * scale];
  }
  const middle = rotate({ x: anchor.x + (sx * w) / 2, y: anchor.y + (sy * h) / 2 }, anchor, el.angle);
  const next = { ...el, x: middle.x - w / 2, y: middle.y - h / 2, w, h };
  if (el.points) {
    const scaleX = el.w ? w / el.w : 1;
    const scaleY = el.h ? h / el.h : 1;
    next.points = el.points.map((n, i) => round(n * (i % 2 ? scaleY : scaleX)));
  }
  return next;
}
