import { describe, expect, it } from 'vitest';

import {
  arrowEnds,
  center,
  corners,
  hitTest,
  resized,
  seedOf,
  simplify,
  strokeElement,
  turned,
  linkFrom,
  fillTarget,
  lassoed,
  restacked,
} from './sketchModel';
import { drawElement, roughFor, strokePath, themes } from './sketchRender';
import type { Theme } from './sketchRender';
import type { SketchElement } from './sketchModel';

const rect = (id: string, x: number, y: number, angle = 0): SketchElement => ({
  id,
  type: 'rect',
  x,
  y,
  w: 100,
  h: 60,
  angle,
  z: 0,
  style: 'sketchy',
});
const map = (...elements: SketchElement[]) => new Map(elements.map(el => [el.id, el]));

describe('sketchModel', () => {
  it('finds a turned shape where it is drawn, not where it was', () => {
    const el = rect('a', 0, 0, Math.PI / 2);

    expect(hitTest([el], { x: 50, y: 75 }, map(el))).toBe(el);
    expect(hitTest([el], { x: 2, y: 30 }, map(el))).toBeUndefined();
  });

  it('keeps the opposite corner still when a turned shape is resized', () => {
    const el = rect('a', 10, 20, 0.7);
    const before = corners(el)[0];

    const after = resized(el, 1, 1, { x: 200, y: 220 });

    expect(corners(after)[0].x).toBeCloseTo(before.x);
    expect(corners(after)[0].y).toBeCloseTo(before.y);
    expect(corners(after)[2].x).toBeCloseTo(200);
    expect(corners(after)[2].y).toBeCloseTo(220);
  });

  it('turns an element around the middle of a selection', () => {
    const after = turned(rect('a', 100, 0), { x: 0, y: 30 }, Math.PI);

    expect(center(after).x).toBeCloseTo(-150);
    expect(center(after).y).toBeCloseTo(30);
    expect(after.angle).toBeCloseTo(Math.PI);
  });

  it('ends an attached arrow at the edges of its shapes, and follows them', () => {
    const a = rect('a', 0, 0);
    const b = rect('b', 300, 0);
    const arrow: SketchElement = {
      id: 'c',
      type: 'arrow',
      x: 0,
      y: 0,
      w: 1,
      h: 1,
      angle: 0,
      z: 0,
      style: 'clean',
      from: 'a',
      to: 'b',
    };

    const [start, end] = arrowEnds(arrow, map(a, b, arrow));
    expect(start).toEqual({ x: 104, y: 30 });
    expect(end).toEqual({ x: 296, y: 30 });

    const [, lower] = arrowEnds(arrow, map(a, { ...b, y: 400 }, arrow));
    expect(lower.y).toBeGreaterThan(300);
  });

  it('drops the points of a stroke that lie on a straight line', () => {
    const line = Array.from({ length: 50 }, (_, i) => ({ x: i, y: i }));

    expect(simplify(line, 0.5)).toEqual([line[0], line[49]]);
    expect(strokeElement([...line, { x: 80, y: 0 }], 'clean', 0.5).points).toEqual([0, 0, 49, 49, 80, 0]);
  });

  it('keeps a very long stroke within what can be saved', () => {
    const zigzag = Array.from({ length: 9000 }, (_, i) => ({ x: i, y: i % 2 ? 40 : 0 }));

    expect(strokeElement(zigzag, 'clean', 0.5).points!.length).toBeLessThanOrEqual(4000);
  });

  it('gives an element the same seed every time', () => {
    expect(seedOf('abc')).toBe(seedOf('abc'));
    expect(seedOf('abc')).not.toBe(seedOf('abd'));
  });

  it('steps past the next element that overlaps, not one out of the way', () => {
    const list = [rect('a', 0, 0), rect('far', 500, 0), rect('b', 20, 20)].map((el, i) => ({ ...el, z: i }));
    const order = (elements: SketchElement[]) => elements.map(el => el.id);

    const up = restacked(list, new Set(['a']), 'forward');
    expect(order(up)).toEqual(['far', 'b', 'a']);
    expect(up.map(el => el.z)).toEqual([0, 1, 2]);
    expect(order(restacked(up, new Set(['a']), 'backward'))).toEqual(['far', 'a', 'b']);
    // nothing over it to get past
    expect(restacked(list, new Set(['far']), 'forward')).toBe(list);
  });

  it('goes around what a lasso is drawn right around, however its box sits', () => {
    const list: SketchElement[] = [{ ...rect('round', 0, 0), type: 'ellipse', w: 100, h: 100 }, rect('out', 90, 90)];
    const byId = new Map(list.map(el => [el.id, el]));
    // a loop that cuts off the corners of the circle's box but not the circle
    const loop = [
      [20, -10],
      [80, -10],
      [110, 20],
      [110, 80],
      [80, 110],
      [20, 110],
      [-10, 80],
      [-10, 20],
    ].map(([x, y]) => ({ x, y }));

    expect(lassoed(list, loop, byId).map(el => el.id)).toEqual(['round']);
  });

  it('fills a pencil stroke only when it makes a loop', () => {
    const stroke = (id: string, points: number[]): SketchElement => ({
      ...rect(id, 0, 0),
      type: 'draw',
      w: 100,
      h: 100,
      points,
    });
    const loop = stroke('loop', [0, 0, 100, 0, 100, 100, 0, 100, 0, 6]);
    const open = stroke('open', [0, 0, 100, 0, 100, 100]);
    const byId = new Map([loop, open].map(el => [el.id, el]));

    expect(fillTarget([loop, open], { x: 50, y: 50 }, byId)).toBe(loop);
    expect(fillTarget([open], { x: 80, y: 20 }, byId)).toBeUndefined();
  });

  it('draws a saved stroke along its points, though few are kept on a straight run', () => {
    const stroke: SketchElement = { ...rect('s', 0, 0), type: 'draw', points: [0, 0, 100, 0, 100, 100] };
    const ctx = document.createElement('canvas').getContext('2d')!;

    for (const [x, y] of [
      [50, 0],
      [90, 0],
      [100, 40],
    ]) {
      expect(ctx.isPointInPath(strokePath(stroke), x, y)).toBe(true);
    }
  });

  it('draws in the ink of the theme on a board of any color', () => {
    const canvas = Object.assign(document.createElement('canvas'), { width: 100, height: 100 });
    const el: SketchElement = { ...rect('ink', 10, 10), w: 60, h: 60, strokeWidth: 3 };
    const ctx = canvas.getContext('2d')!;
    // the lightness of the strongest pixel drawn
    const drawn = (theme: Theme) => {
      ctx.clearRect(0, 0, 100, 100);
      drawElement(ctx, roughFor(canvas), el, new Map(), theme);
      const { data } = ctx.getImageData(0, 0, 100, 100);
      let strongest = 0;
      for (let i = 0; i < data.length; i += 4) if (data[i + 3] > data[strongest + 3]) strongest = i;
      return data[strongest];
    };

    expect(drawn({ ...themes.light, background: '#eaf3ff' })).toBeLessThan(100);
    expect(drawn({ ...themes.dark, background: '#1a2540' })).toBeGreaterThan(180);
  });

  it('takes only addresses that are safe to open', () => {
    expect(linkFrom(' example.com/a ')).toBe('https://example.com/a');
    expect(linkFrom('mailto:a@example.com')).toBe('mailto:a@example.com');
    expect(linkFrom('localhost:8080/x')).toBe('https://localhost:8080/x');
    for (const bad of ['javascript:alert(1)', 'data:text/html,x', 'file:///etc/passwd', '']) {
      expect(linkFrom(bad)).toBeUndefined();
    }
  });
});
