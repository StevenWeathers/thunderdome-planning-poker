// SPIKE: draw to shape. Each ideal shape is laid over the stroke and the closest one wins, if any is close enough.

export type Spot = { x: number; y: number };

export type Recognized =
  | { type: 'rectangle' | 'diamond' | 'ellipse'; x: number; y: number; w: number; h: number; angle: number }
  | { type: 'line' | 'arrow'; from: Spot; to: Spot };

const SAMPLES = 96;
/** how far apart the ends of a closed shape may be, as a share of the length drawn */
const CLOSED_GAP = 0.2;
/** how far a closed stroke may stray from a shape on average, as a share of the shape's size */
const MAX_ERROR = 0.055;
/** how far the shaft of a line or arrow may bow, as a share of its length */
const MAX_BOW = 0.1;
const DEGREE = Math.PI / 180;

const distance = (a: Spot, b: Spot) => Math.hypot(a.x - b.x, a.y - b.y);

function lengthOf(points: Spot[]) {
  let total = 0;
  for (let i = 1; i < points.length; i++) total += distance(points[i - 1], points[i]);
  return total;
}

/** evenly spaced along the path, so that where the hand slowed down doesn't count for more */
function resample(points: Spot[], count: number) {
  const step = lengthOf(points) / (count - 1);
  const out = [points[0]];
  let from = points[0];
  let walked = 0;
  for (let i = 1; i < points.length && out.length < count; i++) {
    const to = points[i];
    let span = distance(from, to);
    while (walked + span >= step && out.length < count) {
      const t = (step - walked) / span;
      from = { x: from.x + (to.x - from.x) * t, y: from.y + (to.y - from.y) * t };
      out.push(from);
      span = distance(from, to);
      walked = 0;
    }
    walked += span;
    from = to;
  }
  while (out.length < count) out.push(points[points.length - 1]);
  return out;
}

function toSegment(p: Spot, a: Spot, b: Spot) {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const along = dx || dy ? Math.max(0, Math.min(1, ((p.x - a.x) * dx + (p.y - a.y) * dy) / (dx * dx + dy * dy))) : 0;
  return Math.hypot(p.x - a.x - along * dx, p.y - a.y - along * dy);
}

function toPath(p: Spot, path: Spot[]) {
  let nearest = Infinity;
  for (let i = 1; i < path.length; i++) nearest = Math.min(nearest, toSegment(p, path[i - 1], path[i]));
  return nearest;
}

const mean = (values: number[]) => values.reduce((sum, v) => sum + v, 0) / values.length;

type Kind = 'rectangle' | 'diamond' | 'ellipse';

/** the outline of a shape of this size around the origin, closed */
function outline(kind: Kind, w: number, h: number): Spot[] {
  const [a, b] = [w / 2, h / 2];
  const corners =
    kind === 'rectangle'
      ? [
          { x: -a, y: -b },
          { x: a, y: -b },
          { x: a, y: b },
          { x: -a, y: b },
        ]
      : kind === 'diamond'
        ? [
            { x: 0, y: -b },
            { x: a, y: 0 },
            { x: 0, y: b },
            { x: -a, y: 0 },
          ]
        : Array.from({ length: 48 }, (_, i) => ({
            x: a * Math.cos((i / 48) * 2 * Math.PI),
            y: b * Math.sin((i / 48) * 2 * Math.PI),
          }));
  return [...corners, corners[0]];
}

function turnedBy(points: Spot[], angle: number) {
  const [cos, sin] = [Math.cos(angle), Math.sin(angle)];
  return points.map(p => ({ x: p.x * cos - p.y * sin, y: p.x * sin + p.y * cos }));
}

function fit(points: Spot[], kind: Kind, angle: number) {
  const level = turnedBy(points, -angle);
  const xs = level.map(p => p.x);
  const ys = level.map(p => p.y);
  const [minX, maxX, minY, maxY] = [Math.min(...xs), Math.max(...xs), Math.min(...ys), Math.max(...ys)];
  const [w, h] = [maxX - minX, maxY - minY];
  if (!w || !h) return;
  const middle = { x: (minX + maxX) / 2, y: (minY + maxY) / 2 };
  const centred = level.map(p => ({ x: p.x - middle.x, y: p.y - middle.y }));
  const ideal = outline(kind, w, h);
  // both ways around: the stroke has to keep to the shape, and go all the way round it
  const error =
    Math.max(
      mean(centred.map(p => toPath(p, ideal))),
      mean(resample(ideal, SAMPLES / 2).map(p => toPath(p, centred))),
    ) /
    ((w + h) / 2);
  const [centre] = turnedBy([middle], angle);
  return { error, shape: { type: kind, x: centre.x - w / 2, y: centre.y - h / 2, w, h, angle } };
}

function closed(points: Spot[]): Recognized | undefined {
  let best: ReturnType<typeof fit>;
  for (const kind of ['rectangle', 'diamond', 'ellipse'] as const) {
    const level = fit(points, kind, 0);
    let turned = level;
    // a diamond turned far enough is a rectangle, so it is only tried nearly level
    const most = kind === 'diamond' ? 12 : 42;
    for (let degrees = -most; degrees <= most; degrees += 3) {
      const at = fit(points, kind, degrees * DEGREE);
      if (at && (!turned || at.error < turned.error)) turned = at;
    }
    // drawn level unless turning it fits clearly better
    const pick =
      level && turned && (level.error < turned.error * 1.2 || Math.abs(turned.shape.angle) < 7 * DEGREE)
        ? level
        : turned;
    if (pick && (!best || pick.error < best.error)) best = pick;
  }
  return best && best.error <= MAX_ERROR ? best.shape : undefined;
}

/** a line, or a shaft with its head drawn on the end of it without lifting */
function open(points: Spot[]): Recognized | undefined {
  const from = points[0];
  let tip = 0;
  for (let i = 1; i < points.length; i++) if (distance(from, points[i]) > distance(from, points[tip])) tip = i;
  const to = points[tip];
  const long = distance(from, to);
  // the head comes back to the tip, so the shaft ends where the stroke first gets there
  const reached = points.findIndex(p => distance(from, p) > long * 0.95);
  const shaft = points.slice(0, reached + 1);
  if (shaft.some(p => toSegment(p, from, to) > long * MAX_BOW) || lengthOf(shaft) > long * 1.2) return;
  const head = points.slice(reached);
  if (lengthOf(head) < long * 0.1) return { type: 'line', from, to };
  const reach = Math.max(...head.map(p => distance(p, to)));
  return reach > long * 0.06 && reach < long * 0.45 ? { type: 'arrow', from, to } : undefined;
}

/** what a stroke was meant to be, or nothing when it should stay as it was drawn */
export function recognize(raw: Spot[], minSize = 20): Recognized | undefined {
  if (raw.length < 3) return;
  const xs = raw.map(p => p.x);
  const ys = raw.map(p => p.y);
  if (Math.max(Math.max(...xs) - Math.min(...xs), Math.max(...ys) - Math.min(...ys)) < minSize) return;
  const points = resample(raw, SAMPLES);
  const around = lengthOf(points);
  const isClosed = distance(points[0], points[points.length - 1]) < around * CLOSED_GAP;
  // an arrow's head can bring its end back close to its start only when it is mostly head, so closed wins
  return isClosed ? closed(points) : open(points);
}
