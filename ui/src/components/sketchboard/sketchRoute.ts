// The way of an elbow arrow: across and down only, out of the sides of the shapes it is attached to and around them.
// Only those two shapes are kept clear of, not whatever else lies between.
import type { Box, Point } from './sketchModel';

/** how far an end goes straight out of its shape before it may turn */
const STUB = 20;
/** between an attached end and its shape */
const GAP = 4;
// right, down, left, up: turned about is two along
const HEADINGS = [
  { x: 1, y: 0 },
  { x: 0, y: 1 },
  { x: -1, y: 0 },
  { x: 0, y: -1 },
];
// more than any length, so the way with the fewest turns is taken
const TURN = 1e9;

export const across = (a: Point, b: Point) => Math.abs(b.y - a.y) <= Math.abs(b.x - a.x);

/** where an end leaves a shape: the middle of a side, facing across or down towards a point */
export function sidePoint(box: Box, horizontal: boolean, toward: Point): Point {
  const c = { x: box.x + box.w / 2, y: box.y + box.h / 2 };
  return horizontal
    ? { x: toward.x >= c.x ? box.x + box.w + GAP : box.x - GAP, y: c.y }
    : { x: c.x, y: toward.y >= c.y ? box.y + box.h + GAP : box.y - GAP };
}

const middle = (box: Box): Point => ({ x: box.x + box.w / 2, y: box.y + box.h / 2 });

/** the side of a shape that faces a point, as whether it is the left or right one */
const faces = (box: Box, toward: Point) => {
  const c = middle(box);
  return Math.abs(toward.x - c.x) / (box.w / 2 + GAP) >= Math.abs(toward.y - c.y) / (box.h / 2 + GAP);
};

/** without points that are passed straight through or are where the one before is */
export function tidied(path: Point[]) {
  const same = (a: number, b: number) => Math.abs(a - b) < 0.5;
  const out: Point[] = [];
  for (const p of path) {
    const [a, b] = [out.at(-2), out.at(-1)];
    if (b && same(b.x, p.x) && same(b.y, p.y)) continue;
    if (a && b && ((same(a.x, b.x) && same(b.x, p.x)) || (same(a.y, b.y) && same(b.y, p.y)))) out.pop();
    out.push(p);
  }
  // both ends stay, even when they are in one place
  return out.length > 1 ? out : [path[0], path[path.length - 1]];
}

const within = (box: Box, a: Point, b: Point) =>
  Math.min(a.x, b.x) < box.x + box.w &&
  Math.max(a.x, b.x) > box.x &&
  Math.min(a.y, b.y) < box.y + box.h &&
  Math.max(a.y, b.y) > box.y;

const grown = (box: Box, by: number): Box => ({
  x: box.x - by,
  y: box.y - by,
  w: box.w + 2 * by,
  h: box.h + 2 * by,
});

/** the shortest way with the fewest turns along the lines that matter, or nothing if there is none */
function search(from: Point, to: Point, heading: number, arriving: number, boxes: Box[]): Point[] | undefined {
  const [midX, midY] = [(from.x + to.x) / 2, (from.y + to.y) / 2];
  const lines = (values: number[]) => [...new Set(values)].sort((a, b) => a - b);
  const xs = lines([from.x, to.x, midX, ...boxes.flatMap(b => [b.x - STUB, b.x + b.w + STUB])]);
  const ys = lines([from.y, to.y, midY, ...boxes.flatMap(b => [b.y - STUB, b.y + b.h + STUB])]);
  const solid = boxes.map(box => grown(box, STUB - GAP - 1));
  type State = { x: number; y: number; dir: number; cost: number; last?: State };
  const key = (s: State) => `${s.x},${s.y},${s.dir}`;
  const first: State = { x: xs.indexOf(from.x), y: ys.indexOf(from.y), dir: heading, cost: 0 };
  const open: State[] = [first];
  const best = new Map([[key(first), 0]]);
  let found: State | undefined;

  while (open.length) {
    let at = 0;
    for (let i = 1; i < open.length; i++) if (open[i].cost < open[at].cost) at = i;
    const state = open.splice(at, 1)[0];
    if (found && state.cost >= found.cost) break;
    if (xs[state.x] === to.x && ys[state.y] === to.y) {
      // never back into where it has to come from
      if (state.dir === (arriving + 2) % 4) continue;
      const turn = state.dir !== arriving ? TURN : 0;
      if (!found || state.cost + turn < found.cost) found = { ...state, cost: state.cost + turn };
      continue;
    }
    HEADINGS.forEach((step, dir) => {
      if (dir === (state.dir + 2) % 4) return;
      const [x, y] = [state.x + step.x, state.y + step.y];
      if (x < 0 || y < 0 || x >= xs.length || y >= ys.length) return;
      const a = { x: xs[state.x], y: ys[state.y] };
      const b = { x: xs[x], y: ys[y] };
      if (solid.some(box => within(box, a, b))) return;
      const length = Math.abs(b.x - a.x) + Math.abs(b.y - a.y);
      // of ways as good as each other, the one down the middle
      const centered = (step.x === 0 && a.x === midX) || (step.y === 0 && a.y === midY);
      const cost = state.cost + length * (centered ? 0.999 : 1) + (state.dir === dir ? 0 : TURN);
      const next: State = { x, y, dir, cost, last: state };
      if (cost < (best.get(key(next)) ?? Infinity)) {
        best.set(key(next), cost);
        open.push(next);
      }
    });
  }
  if (!found) return;
  const path: Point[] = [];
  for (let s: State | undefined = found; s; s = s.last) path.unshift({ x: xs[s.x], y: ys[s.y] });
  return path;
}

/** the way between two ends, which leave the shapes they are attached to */
export function elbowRoute(start: Point, end: Point, from?: Box, to?: Box): Point[] {
  const leave = (box: Box | undefined, at: Point, other: Point) => {
    if (!box) {
      // a free end sets off along whichever way there is further to go
      const heading = across(at, other) ? (other.x >= at.x ? 0 : 2) : other.y >= at.y ? 1 : 3;
      return { at, out: at, heading };
    }
    const side = sidePoint(box, faces(box, other), other);
    const c = middle(box);
    const heading = side.y === c.y ? (side.x > c.x ? 0 : 2) : side.y > c.y ? 1 : 3;
    const step = HEADINGS[heading];
    return { at: side, out: { x: side.x + step.x * STUB, y: side.y + step.y * STUB }, heading };
  };
  const a = leave(from, start, to ? middle(to) : end);
  const b = leave(to, end, from ? middle(from) : start);
  const boxes = [from, to].filter(box => box !== undefined);
  const arriving = (b.heading + 2) % 4;
  const way = search(a.out, b.out, a.heading, arriving, boxes) ??
    // shapes on top of one another leave no way around
    search(a.out, b.out, a.heading, arriving, []) ?? [a.out, { x: b.out.x, y: a.out.y }, b.out];
  return tidied([a.at, ...way, b.at]);
}

/** a way with bends of its own, its first and last kept in line with ends that have moved */
export function squared(path: Point[], firstAcross: boolean, lastAcross: boolean): Point[] {
  const out = path.map(p => ({ ...p }));
  const [start, end] = [out[0], out[out.length - 1]];
  if (out.length < 3) return out;
  if (firstAcross) out[1].y = start.y;
  else out[1].x = start.x;
  if (lastAcross) out[out.length - 2].y = end.y;
  else out[out.length - 2].x = end.x;
  return out;
}

/** one segment moved sideways. Where it holds an end, the end stays and a short step out of it is added */
export function slid(path: Point[], segment: number, by: Point): Point[] {
  const out = path.map(p => ({ ...p }));
  const flat = across(out[segment], out[segment + 1]);
  const stub = (end: Point, toward: Point): Point => {
    const length = Math.hypot(toward.x - end.x, toward.y - end.y) || 1;
    const reach = Math.min(STUB, length / 2) / length;
    return { x: end.x + (toward.x - end.x) * reach, y: end.y + (toward.y - end.y) * reach };
  };
  let at = segment;
  if (at === 0) {
    const s = stub(out[0], out[1]);
    out.splice(1, 0, s, { ...s });
    at = 2;
  }
  if (at + 1 === out.length - 1) {
    const s = stub(out[at + 1], out[at]);
    out.splice(at + 1, 0, { ...s }, s);
  }
  for (const p of [out[at], out[at + 1]]) {
    if (flat) p.y += by.y;
    else p.x += by.x;
  }
  return out;
}
