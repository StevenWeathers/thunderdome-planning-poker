// Phase 0 spike of Sketchboard: the elements of a board and the geometry on them. Every element has an angle, so that
// rotation is part of the stored form from the start. Elements are never changed in place: a change makes a new object,
// which is what undo and the render cache rely on.

export type SketchKind = 'rect' | 'note' | 'text' | 'draw' | 'arrow';
export type SketchStyle = 'sketchy' | 'clean';

export interface Point {
  x: number;
  y: number;
}

export interface SketchElement {
  id: string;
  type: SketchKind;
  /** the top left before rotation. For an arrow, its start */
  x: number;
  y: number;
  /** for an arrow, the offset of its end from its start, which may be negative */
  w: number;
  h: number;
  /** radians, clockwise around the middle of the element */
  angle: number;
  /** orders elements from back to front */
  z: number;
  /** how a shape or line is drawn. A sticky note looks the same either way */
  style: SketchStyle;
  /** a freehand stroke, as x, y offsets from x and y */
  points?: number[];
  /** one per point, only from a device that reports it */
  pressures?: number[];
  text?: string;
  /** the shapes an arrow's ends are attached to */
  from?: string;
  to?: string;
  /** elements that are selected and moved as one */
  group?: string;
}

/** as the API enforces them, see thunderdome/sketchboard.go */
export const MAX_ELEMENTS = 5000;
export const MAX_POINTS = 2000;
export const MAX_TEXT = 2000;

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

export const isShape = (el: SketchElement) => el.type !== 'arrow' && el.type !== 'draw';

/** where a line from the shape's middle towards a point leaves the shape, a little way out */
function edgeToward(el: SketchElement, target: Point, gap = 4): Point {
  const c = center(el);
  const local = rotate(target, c, -el.angle);
  const dx = local.x - c.x;
  const dy = local.y - c.y;
  if (dx === 0 && dy === 0) return c;
  const scale = Math.min(
    (el.w / 2 + gap) / Math.abs(dx || 1e-9),
    (el.h / 2 + gap) / Math.abs(dy || 1e-9),
    1, // the target is inside the shape
  );
  return rotate({ x: c.x + dx * scale, y: c.y + dy * scale }, c, el.angle);
}

/** the two ends of an arrow as drawn, which follow the shapes they are attached to */
export function arrowEnds(el: SketchElement, byId: Map<string, SketchElement>): [Point, Point] {
  const from = el.from ? byId.get(el.from) : undefined;
  const to = el.to ? byId.get(el.to) : undefined;
  const c = center(el);
  const start = rotate({ x: el.x, y: el.y }, c, el.angle);
  const end = rotate({ x: el.x + el.w, y: el.y + el.h }, c, el.angle);
  const towardStart = from ? center(from) : start;
  const towardEnd = to ? center(to) : end;
  return [from ? edgeToward(from, towardEnd) : start, to ? edgeToward(to, towardStart) : end];
}

export function bounds(el: SketchElement, byId: Map<string, SketchElement>): Box {
  return boxOf(el.type === 'arrow' ? arrowEnds(el, byId) : corners(el));
}

function distanceToSegment(p: Point, a: Point, b: Point) {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const length = dx * dx + dy * dy;
  const t = length === 0 ? 0 : Math.max(0, Math.min(1, ((p.x - a.x) * dx + (p.y - a.y) * dy) / length));
  return Math.hypot(p.x - a.x - t * dx, p.y - a.y - t * dy);
}

export function hits(el: SketchElement, at: Point, byId: Map<string, SketchElement>, slack = 6): boolean {
  if (el.type === 'arrow') {
    const [a, b] = arrowEnds(el, byId);
    return distanceToSegment(at, a, b) <= slack;
  }
  const local = rotate(at, center(el), -el.angle);
  const inside =
    local.x >= el.x - slack &&
    local.x <= el.x + el.w + slack &&
    local.y >= el.y - slack &&
    local.y <= el.y + el.h + slack;
  if (!inside || el.type !== 'draw') return inside;
  const points = el.points ?? [];
  if (points.length === 2) return true;
  for (let i = 2; i < points.length; i += 2) {
    const a = { x: el.x + points[i - 2], y: el.y + points[i - 1] };
    const b = { x: el.x + points[i], y: el.y + points[i + 1] };
    if (distanceToSegment(local, a, b) <= slack) return true;
  }
  return false;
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
  const keep = new Uint8Array(points.length);
  keep[0] = keep[points.length - 1] = 1;
  const spans: [number, number][] = [[0, points.length - 1]];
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
  const w = Math.max(min, (local.x - anchor.x) * sx);
  const h = Math.max(min, (local.y - anchor.y) * sy);
  const middle = rotate({ x: anchor.x + (sx * w) / 2, y: anchor.y + (sy * h) / 2 }, anchor, el.angle);
  const next = { ...el, x: middle.x - w / 2, y: middle.y - h / 2, w, h };
  if (el.points) {
    const scaleX = el.w ? w / el.w : 1;
    const scaleY = el.h ? h / el.h : 1;
    next.points = el.points.map((n, i) => round(n * (i % 2 ? scaleY : scaleX)));
  }
  return next;
}

/** a card made of simpler elements in one group, as the UI element library would insert */
export function cardElements(
  at: Point,
  style: SketchStyle,
  words: { title: string; text: string; button: string },
): SketchElement[] {
  const group = newId();
  const part = (type: SketchKind, x: number, y: number, w: number, h: number, text?: string): SketchElement => ({
    id: newId(),
    type,
    x: at.x + x,
    y: at.y + y,
    w,
    h,
    angle: 0,
    z: 0,
    style,
    group,
    ...(text ? { text } : {}),
  });
  return [
    part('rect', 0, 0, 220, 150),
    part('text', 12, 10, 196, 24, words.title),
    part('text', 12, 44, 196, 48, words.text),
    part('rect', 128, 106, 80, 30, words.button),
  ];
}
