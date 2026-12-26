// Drawing a Sketchboard onto a canvas. rough.js gives shapes their hand drawn lines and perfect-freehand the outline
// of a pen stroke. Both results are kept per element object, so that only what changed is worked out again.
import rough from 'roughjs';
import type { RoughCanvas } from 'roughjs/bin/canvas';
import type { Drawable, Options } from 'roughjs/bin/core';
import { getStroke } from 'perfect-freehand';

import { HAND, NOTE_TILT, sticky } from '../diagram/stickyNote';
import { arrowEnds, bounds, center, overlaps, seedOf } from './sketchModel';
import type { Box, Point, SketchElement } from './sketchModel';

export interface View {
  /** where the board's origin is on screen, in CSS pixels */
  x: number;
  y: number;
  zoom: number;
}

export interface Theme {
  ink: string;
  note: { fill: string; ink: string };
  background: string;
}

export const themes: Record<'light' | 'dark', Theme> = {
  light: { ink: '#1f2937', note: sticky.light, background: '#ffffff' },
  dark: { ink: '#e5e7eb', note: sticky.dark, background: '#111827' },
};

const FONT = '16px ui-sans-serif, system-ui, sans-serif';
const LINE_HEIGHT = 20;
const NOTE_FONT = `italic 16px ${HAND}`;

const drawables = new WeakMap<SketchElement, Drawable>();
const strokes = new WeakMap<SketchElement, Path2D>();
const lines = new WeakMap<SketchElement, string[]>();

export function strokePath(el: SketchElement) {
  let path = strokes.get(el);
  if (path) return path;
  const points = el.points ?? [];
  const input: number[][] = [];
  for (let i = 0; i < points.length; i += 2) {
    input.push([points[i], points[i + 1], el.pressures?.[i / 2] ?? 0.5]);
  }
  const outline = getStroke(input, {
    size: 5,
    thinning: 0.5,
    smoothing: 0.5,
    streamline: 0.4,
    simulatePressure: !el.pressures,
    last: true,
  });
  path = new Path2D();
  outline.forEach(([x, y], i) => {
    const [nextX, nextY] = outline[(i + 1) % outline.length];
    if (i === 0) path!.moveTo(x, y);
    path!.quadraticCurveTo(x, y, (x + nextX) / 2, (y + nextY) / 2);
  });
  path.closePath();
  strokes.set(el, path);
  return path;
}

function roughOptions(el: SketchElement, theme: Theme): Options {
  return {
    seed: seedOf(el.id),
    stroke: theme.ink,
    strokeWidth: 1.5,
    roughness: 1.2,
  };
}

// a drawable holds the colours it was made with, so each theme keeps its own
const darkDrawables = new WeakMap<SketchElement, Drawable>();

function sketchyRect(roughCanvas: RoughCanvas, el: SketchElement, theme: Theme) {
  const cache = theme === themes.dark ? darkDrawables : drawables;
  let drawable = cache.get(el);
  if (!drawable) {
    drawable = roughCanvas.generator.rectangle(0, 0, el.w, el.h, roughOptions(el, theme));
    cache.set(el, drawable);
  }
  roughCanvas.draw(drawable);
}

function wrap(ctx: CanvasRenderingContext2D, el: SketchElement) {
  let wrapped = lines.get(el);
  if (wrapped) return wrapped;
  wrapped = [];
  for (const paragraph of (el.text ?? '').split('\n')) {
    let line = '';
    for (const word of paragraph.split(' ')) {
      const longer = line ? `${line} ${word}` : word;
      if (line && ctx.measureText(longer).width > el.w - (el.type === 'note' ? 24 : 16)) {
        wrapped.push(line);
        line = word;
      } else line = longer;
    }
    wrapped.push(line);
  }
  lines.set(el, wrapped);
  return wrapped;
}

function drawText(ctx: CanvasRenderingContext2D, el: SketchElement, color: string) {
  if (!el.text) return;
  // set before wrapping, which measures with it
  ctx.font = el.type === 'note' ? NOTE_FONT : FONT;
  ctx.fillStyle = color;
  ctx.textBaseline = 'top';
  const centered = el.type === 'rect' || el.type === 'note';
  ctx.textAlign = centered ? 'center' : 'start';
  const wrapped = wrap(ctx, el);
  const top = centered ? (el.h - wrapped.length * LINE_HEIGHT) / 2 + 2 : 2;
  const left = centered ? el.w / 2 : ctx.direction === 'rtl' ? el.w : 0;
  wrapped.forEach((line, i) => ctx.fillText(line, left, top + i * LINE_HEIGHT));
}

// the same note a diagram has: a shadow under a plain yellow square, slightly askew
function drawNote(ctx: CanvasRenderingContext2D, el: SketchElement, theme: Theme) {
  ctx.translate(el.w / 2, el.h / 2);
  ctx.rotate((NOTE_TILT * Math.PI) / 180);
  ctx.translate(-el.w / 2, -el.h / 2);
  ctx.fillStyle = 'rgba(0, 0, 0, 0.12)';
  ctx.beginPath();
  ctx.roundRect(3, 4, el.w, el.h, 2);
  ctx.fill();
  ctx.fillStyle = theme.note.fill;
  ctx.beginPath();
  ctx.roundRect(0, 0, el.w, el.h, 2);
  ctx.fill();
}

function drawArrow(
  ctx: CanvasRenderingContext2D,
  roughCanvas: RoughCanvas,
  el: SketchElement,
  [a, b]: [Point, Point],
  theme: Theme,
) {
  const angle = Math.atan2(b.y - a.y, b.x - a.x);
  const head = [-1, 1].map(side => ({
    x: b.x - 12 * Math.cos(angle + side * 0.45),
    y: b.y - 12 * Math.sin(angle + side * 0.45),
  }));
  if (el.style === 'sketchy') {
    // not kept: the ends move with the shapes they are attached to
    const options = { ...roughOptions(el, theme), roughness: 0.8 };
    roughCanvas.line(a.x, a.y, b.x, b.y, options);
    head.forEach(h => roughCanvas.line(b.x, b.y, h.x, h.y, options));
    return;
  }
  ctx.strokeStyle = theme.ink;
  ctx.lineWidth = 1.5;
  ctx.beginPath();
  ctx.moveTo(a.x, a.y);
  ctx.lineTo(b.x, b.y);
  ctx.moveTo(head[0].x, head[0].y);
  ctx.lineTo(b.x, b.y);
  ctx.lineTo(head[1].x, head[1].y);
  ctx.stroke();
}

export function drawElement(
  ctx: CanvasRenderingContext2D,
  roughCanvas: RoughCanvas,
  el: SketchElement,
  byId: Map<string, SketchElement>,
  theme: Theme,
) {
  if (el.type === 'arrow') {
    drawArrow(ctx, roughCanvas, el, arrowEnds(el, byId), theme);
    return;
  }
  const c = center(el);
  ctx.save();
  ctx.translate(c.x, c.y);
  ctx.rotate(el.angle);
  ctx.translate(-el.w / 2, -el.h / 2);
  if (el.type === 'draw') {
    ctx.fillStyle = theme.ink;
    ctx.fill(strokePath(el));
  } else if (el.type === 'note') {
    drawNote(ctx, el, theme);
  } else if (el.type === 'rect') {
    if (el.style === 'sketchy') sketchyRect(roughCanvas, el, theme);
    else {
      ctx.strokeStyle = theme.ink;
      ctx.lineWidth = 1.5;
      ctx.strokeRect(0, 0, el.w, el.h);
    }
  }
  drawText(ctx, el, el.type === 'note' ? theme.note.ink : theme.ink);
  ctx.restore();
}

export const roughFor = (canvas: HTMLCanvasElement) => rough.canvas(canvas);

/** draws the elements that can be seen, and gives how many that was */
export function drawScene(
  canvas: HTMLCanvasElement,
  roughCanvas: RoughCanvas,
  elements: SketchElement[],
  byId: Map<string, SketchElement>,
  view: View,
  theme: Theme,
  ratio: number,
) {
  const ctx = canvas.getContext('2d')!;
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  ctx.setTransform(ratio * view.zoom, 0, 0, ratio * view.zoom, ratio * view.x, ratio * view.y);
  // a margin for lines that stray outside their element
  const visible: Box = {
    x: -view.x / view.zoom - 20,
    y: -view.y / view.zoom - 20,
    w: canvas.width / ratio / view.zoom + 40,
    h: canvas.height / ratio / view.zoom + 40,
  };
  let drawn = 0;
  for (const el of elements) {
    if (!overlaps(bounds(el, byId), visible)) continue;
    drawElement(ctx, roughCanvas, el, byId, theme);
    drawn++;
  }
  return drawn;
}
