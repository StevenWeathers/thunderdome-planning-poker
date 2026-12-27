import { describe, expect, it } from 'vitest';

import { pasted, clipboardText } from './sketchClipboard';
import { toSvg } from './sketchExport';
import { ARROW_HEADS, arrowEnds, arrowPath, bounds, hits, linePath, turned, withPath } from './sketchModel';
import type { Point, SketchElement } from './sketchModel';

const arrow = (more: Partial<SketchElement> = {}): SketchElement => ({
  id: 'ar',
  type: 'arrow',
  x: 0,
  y: 0,
  w: 200,
  h: 0,
  angle: 0,
  z: 2,
  style: 'clean',
  ...more,
});
const rect = (id: string, x: number, y: number): SketchElement => ({
  id,
  type: 'rect',
  x,
  y,
  w: 100,
  h: 60,
  angle: 0,
  z: 1,
  style: 'clean',
});
const map = (...elements: SketchElement[]) => new Map(elements.map(el => [el.id, el]));

/** every segment runs across or down */
const square = (path: Point[]) =>
  path.slice(1).every((p, i) => Math.abs(p.x - path[i].x) < 0.01 || Math.abs(p.y - path[i].y) < 0.01);

/** whether a segment goes through the inside of a shape */
const crosses = (path: Point[], el: SketchElement) =>
  path.slice(1).some((b, i) => {
    const a = path[i];
    return (
      Math.min(a.x, b.x) < el.x + el.w &&
      Math.max(a.x, b.x) > el.x &&
      Math.min(a.y, b.y) < el.y + el.h &&
      Math.max(a.y, b.y) > el.y
    );
  });

describe('an arrow through points', () => {
  it('goes through them, and is taken hold of along the way rather than between its ends', () => {
    const el = arrow({ points: [100, 80] });
    const byId = map(el);

    expect(arrowPath(el, byId)).toEqual([
      { x: 0, y: 0 },
      { x: 100, y: 80 },
      { x: 200, y: 0 },
    ]);
    expect(hits(el, { x: 50, y: 40 }, byId)).toBe(true);
    expect(hits(el, { x: 100, y: 0 }, byId)).toBe(false);
    expect(bounds(el, byId)).toEqual({ x: 0, y: 0, w: 200, h: 80 });
  });

  it('curves through its points without cutting across them', () => {
    const el = arrow({ points: [100, 80], arrowType: 'curved' });
    const drawn = linePath(el, map(el));

    expect(drawn).toContainEqual({ x: 100, y: 80 });
    expect(drawn.length).toBeGreaterThan(10);
    // a quarter of the way along, the curve has bowed away from the straight segment
    const quarter = drawn[Math.floor(drawn.length / 4)];
    expect(quarter.y).toBeGreaterThan(quarter.x * 0.8);
  });

  it('aims its attached ends at the nearest point, which stays put', () => {
    const a = rect('a', 0, 0);
    const b = rect('b', 300, 0);
    const el = arrow({ x: 50, y: 30, w: 300, h: 0, from: 'a', to: 'b', points: [0, 200] });
    const [start, end] = arrowEnds(el, map(a, b, el));

    // out of the bottom of the first, towards the point below it
    expect(start.x).toBeCloseTo(50);
    expect(start.y).toBeCloseTo(64);
    expect(end.y).toBeGreaterThan(60);
    expect(arrowPath(el, map(a, b, el))[1]).toEqual({ x: 50, y: 230 });
  });

  it('keeps every point where it was when it is given a new path', () => {
    const el = arrow({ angle: Math.PI / 2, points: [100, 80] });
    const path = arrowPath(el, map(el));
    const laid = withPath(el, path);

    expect(laid.angle).toBe(0);
    arrowPath(laid, map(laid)).forEach((p, i) => {
      expect(p.x).toBeCloseTo(path[i].x);
      expect(p.y).toBeCloseTo(path[i].y);
    });
  });
});

describe('an elbow arrow', () => {
  it('only runs across and down, between free ends', () => {
    const el = arrow({ h: 100, arrowType: 'elbow' });
    const path = arrowPath(el, map(el));

    expect(path[0]).toEqual({ x: 0, y: 0 });
    expect(path.at(-1)).toEqual({ x: 200, y: 100 });
    expect(path.length).toBeGreaterThan(2);
    expect(square(path)).toBe(true);
  });

  it.each([
    ['beside', 300, 10],
    ['below', 20, 300],
    ['behind and lower', -300, 200],
    ['close by', 130, 90],
  ])('goes around the shapes it is attached to, when one is %s', (_, x, y) => {
    const a = rect('a', 0, 0);
    const b = rect('b', x, y);
    const el = arrow({ x: 50, y: 30, w: x, h: y, from: 'a', to: 'b', arrowType: 'elbow' });
    const path = arrowPath(el, map(a, b, el));

    expect(square(path)).toBe(true);
    expect(crosses(path, a)).toBe(false);
    expect(crosses(path, b)).toBe(false);
  });

  it('stays square with bends of its own as the shapes it is on move', () => {
    const a = rect('a', 0, 0);
    // out to the right, down, and back to the right
    const el = arrow({
      x: 104,
      y: 30,
      w: 192,
      h: 200,
      from: 'a',
      to: 'b',
      arrowType: 'elbow',
      points: [50, 0, 50, 200],
    });
    const path = arrowPath(el, map(a, rect('b', 300, 200), el));
    const later = arrowPath(el, map(a, rect('b', 300, 400), el));

    expect(square(path)).toBe(true);
    expect(square(later)).toBe(true);
    expect(later[1].x).toBe(154);
    expect(later.at(-1)).toEqual({ x: 296, y: 430 });
  });

  it('keeps its own bends through a quarter turn, and when not turned at all', () => {
    const el = arrow({ h: 100, arrowType: 'elbow', points: [150, 0, 150, 100] });
    const around = { x: 100, y: 50 };

    expect(turned(el, around, 0).points).toEqual([150, 0, 150, 100]);
    const quarter = turned(el, around, Math.PI / 2);
    expect(quarter.points).toHaveLength(4);
    expect(square(arrowPath(quarter, map(quarter)))).toBe(true);
  });

  it('is routed afresh, still square, when turned aslant', () => {
    const el = turned(arrow({ h: 100, arrowType: 'elbow', points: [100, 0, 100, 100] }), { x: 100, y: 50 }, 0.3);

    expect(el.angle).toBe(0);
    expect(el.points).toBeUndefined();
    expect(square(arrowPath(el, map(el)))).toBe(true);
  });
});

describe('an arrow drawn and copied', () => {
  const paths = async (more: Partial<SketchElement>) => {
    const { svg } = await toSvg({ elements: [arrow(more)], filled: false });
    return [...new DOMParser().parseFromString(svg, 'image/svg+xml').querySelectorAll('path')].map(path => ({
      d: path.getAttribute('d')!,
      fill: path.getAttribute('fill')!,
    }));
  };

  it('has the usual head at its end alone, unless told otherwise', async () => {
    expect(await paths({})).toHaveLength(2);
    expect(await paths({ endHead: 'none' })).toHaveLength(1);
    expect(await paths({ startHead: 'arrow' })).toHaveLength(3);
  });

  it.each(ARROW_HEADS)('draws a %s head in every style', async head => {
    for (const style of ['clean', 'sketchy', 'cartoon'] as const) {
      expect((await paths({ startHead: head, endHead: 'none', style })).length).toBeGreaterThan(1);
    }
  });

  it('fills a solid head with the ink, and an outlined one with the canvas', async () => {
    const fills = async (endHead: SketchElement['endHead']) =>
      (await paths({ endHead })).map(path => path.fill).filter(fill => fill !== 'none');

    expect(await fills('triangle')).toEqual(['#1f2937']);
    expect(await fills('triangle_outline')).toEqual(['#ffffff']);
  });

  it('is drawn as a curve when curved', async () => {
    const [line] = await paths({ arrowType: 'curved', points: [100, 80] });

    expect(line.d).toContain('C');
  });

  it('keeps its type, heads and points when pasted or brought in', () => {
    const el = arrow({ arrowType: 'curved', startHead: 'bar', endHead: 'none', points: [100, 80] });
    const line = arrow({ id: 'li', type: 'line', arrowType: 'curved', points: [1, 2] });

    expect(pasted(clipboardText([el, line]))).toMatchObject([
      { arrowType: 'curved', startHead: 'bar', endHead: 'none', points: [100, 80] },
      { arrowType: 'curved', points: [1, 2] },
    ]);
  });

  it('drops what the server would refuse', () => {
    const [el, line, box] = pasted(
      clipboardText([
        { ...arrow(), arrowType: 'wiggly', endHead: 'star', points: [1] } as any,
        { ...arrow(), type: 'line', arrowType: 'elbow', startHead: 'bar', points: new Array(202).fill(1) },
        { ...rect('a', 0, 0), arrowType: 'curved', points: [1, 2] },
      ]),
    );

    for (const key of ['arrowType', 'startHead', 'endHead', 'points']) {
      expect(el).not.toHaveProperty(key);
      expect(line).not.toHaveProperty(key);
      expect(box).not.toHaveProperty(key);
    }
  });
});
