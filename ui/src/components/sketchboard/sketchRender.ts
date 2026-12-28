// Drawing a Sketchboard onto a canvas. rough.js gives shapes their hand drawn lines and perfect-freehand the outline
// of a pen stroke. Both results are kept per element object, so that only what changed is worked out again.
import rough from 'roughjs';
import type { RoughCanvas } from 'roughjs/bin/canvas';
import type { Drawable, Options } from 'roughjs/bin/core';
import { getStroke } from 'perfect-freehand';

import { isHex, readableOn, shades } from '../diagram/palette';
import { HAND, NOTE_TILT, sticky } from '../diagram/stickyNote';
import { pathOf } from './sketchPath';
import {
  arrowPath,
  bounds,
  center,
  curveThrough,
  isClosed,
  isLinear,
  linePath,
  linkMark,
  overlaps,
  seedOf,
} from './sketchModel';
import type { ArrowHead, Box, Point, SketchElement } from './sketchModel';
import { canvasColors } from '../global/canvasColors';

export interface View {
  /** where the board's origin is on screen, in CSS pixels */
  x: number;
  y: number;
  zoom: number;
}

export interface Theme {
  name: 'light' | 'dark';
  ink: string;
  background: string;
  /** the picture of an image element, once it has arrived */
  picture?: (id: string) => CanvasImageSource | undefined;
}

export const themes: Record<'light' | 'dark', Theme> = {
  light: { name: 'light', ink: '#1f2937', background: '#ffffff' },
  dark: { name: 'dark', ink: '#e5e7eb', background: '#111827' },
};

const FONT = '16px ui-sans-serif, system-ui, sans-serif';
const LINE_HEIGHT = 20;
export const fonts = {
  hand: HAND,
  sans: 'ui-sans-serif, system-ui, sans-serif',
  serif: 'ui-serif, Georgia, Cambria, serif',
  mono: 'ui-monospace, Consolas, Menlo, monospace',
};

/** how a note or text is written, handwriting being italic as in diagrams */
export function writingOf(el: SketchElement) {
  const size = el.fontSize ?? 16;
  const font = el.font ?? (el.type === 'note' ? 'hand' : 'sans');
  return { size, line: Math.round(size * 1.25), family: fonts[font], italic: font === 'hand' };
}

const canvasFont = ({ size, family, italic }: ReturnType<typeof writingOf>) =>
  `${italic ? 'italic ' : ''}${size}px ${family}`;

/** the paper of a note and the ink on it, which are a sticky note's yellow until colors are chosen */
export function noteColors(el: SketchElement, theme: 'light' | 'dark') {
  const usual = isHex(el.fill) ? readableOn(el.fill) : sticky[theme].ink;

  return {
    fill: el.fill && el.fill !== 'default' ? shades(el.fill, theme).fill : sticky[theme].fill,
    ink: el.color && el.color !== 'default' ? shades(el.color, theme).stroke : usual,
  };
}

const drawables = new WeakMap<SketchElement, Drawable>();
const strokes = new WeakMap<SketchElement, Path2D>();
const lines = new WeakMap<SketchElement, string[]>();

export function strokePath(el: SketchElement) {
  let path = strokes.get(el);
  if (path) return path;
  const points = el.points ?? [];
  // a saved stroke has no points along its straight runs, and smoothing would cut across the corners between them
  const input: number[][] = [];
  for (let i = 0; i < points.length; i += 2) {
    const next = [points[i], points[i + 1], el.pressures?.[i / 2] ?? 0.5];
    const last = input.at(-1);
    if (last) {
      const steps = Math.ceil(Math.hypot(next[0] - last[0], next[1] - last[1]) / 4);
      for (let step = 1; step < steps; step++) input.push(last.map((v, k) => v + ((next[k] - v) * step) / steps));
    }
    input.push(next);
  }
  const outline = getStroke(input, {
    size: [5, 9, 14][(el.strokeWidth ?? 1) - 1],
    thinning: 0.5,
    smoothing: 0.5,
    streamline: 0.4,
    simulatePressure: !el.pressures,
    last: true,
  });
  const curve = outline.map(([x, y], i) => {
    const [nextX, nextY] = outline[(i + 1) % outline.length];
    return `${i ? '' : `M ${x} ${y} `}Q ${x} ${y} ${(x + nextX) / 2} ${(y + nextY) / 2}`;
  });
  path = pathOf(curve.length ? `${curve.join(' ')} Z` : '');
  strokes.set(el, path);
  return path;
}

const inkOf = (el: SketchElement, theme: Theme) =>
  !el.color || el.color === 'default' ? theme.ink : shades(el.color, theme.name).stroke;

/** the color of the words on an element: black or white on a custom fill, unless a color is chosen */
function wordsOf(el: SketchElement, theme: Theme) {
  if (el.type === 'note') return noteColors(el, theme.name).ink;
  const filled = el.type === 'rect' || el.type === 'ellipse' || el.type === 'diamond';
  if (filled && isHex(el.fill) && (!el.color || el.color === 'default')) return readableOn(el.fill);

  return inkOf(el, theme);
}

const lineWidth = (el: SketchElement) => [1.5, 3, 5][(el.strokeWidth ?? 1) - 1];

/** the lengths of line and gap, which grow with the line. None when solid */
function dashes(el: SketchElement) {
  const width = lineWidth(el);
  if (el.dash === 'dashed') return [8 + width, 6 + width];
  if (el.dash === 'dotted') return [1, 4 + width * 1.5];
  return [];
}

function roughOptions(el: SketchElement, theme: Theme): Options {
  return {
    // a broken line drawn twice over would fill in its own gaps
    ...(el.dash ? { strokeLineDash: dashes(el), disableMultiStroke: true } : {}),
    seed: seedOf(el.id),
    stroke: inkOf(el, theme),
    strokeWidth: lineWidth(el),
    roughness: el.style === 'cartoon' ? 2.8 : 1.2,
    bowing: el.style === 'cartoon' ? 2 : 1,
  };
}

// a drawable holds the colours it was made with, so each theme keeps its own
const darkDrawables = new WeakMap<SketchElement, Drawable>();

const diamondPoints = (el: SketchElement): [number, number][] => [
  [el.w / 2, 0],
  [el.w, el.h / 2],
  [el.w / 2, el.h],
  [0, el.h / 2],
];

/** a shape with rounded corners, as the path both ways of drawing it take */
function roundedPath(el: SketchElement) {
  const { w, h } = el;
  if (el.type === 'diamond') {
    // each side stops short of its corners, which are curved through
    const points = diamondPoints(el);
    const towards = ([x, y]: [number, number], [tx, ty]: [number, number]) =>
      `${x + (tx - x) * 0.18} ${y + (ty - y) * 0.18}`;
    const corners = points.map((point, i) => {
      const before = towards(point, points[(i + 3) % 4]);
      return `${i ? 'L' : 'M'} ${before} Q ${point[0]} ${point[1]} ${towards(point, points[(i + 1) % 4])}`;
    });
    return `${corners.join(' ')} Z`;
  }
  const r = Math.min(32, Math.min(w, h) * 0.2);
  return (
    `M ${r} 0 L ${w - r} 0 Q ${w} 0 ${w} ${r} L ${w} ${h - r} Q ${w} ${h} ${w - r} ${h} ` +
    `L ${r} ${h} Q 0 ${h} 0 ${h - r} L 0 ${r} Q 0 0 ${r} 0 Z`
  );
}

/** the outline of a shape, for filling it and for drawing it clean */
function outline(el: SketchElement) {
  if (el.round && el.type !== 'ellipse') return pathOf(roundedPath(el));
  const { w, h } = el;
  if (el.type === 'ellipse') {
    const half = `A ${w / 2} ${h / 2} 0 1 1`;
    return pathOf(`M ${w} ${h / 2} ${half} 0 ${h / 2} ${half} ${w} ${h / 2} Z`);
  }
  if (el.type === 'diamond') return pathOf(`M ${diamondPoints(el).join(' L ').replaceAll(',', ' ')} Z`);
  return pathOf(`M 0 0 H ${w} V ${h} H 0 Z`);
}

function sketchyShape(roughCanvas: RoughCanvas, el: SketchElement, theme: Theme) {
  const cache = theme.name === 'dark' ? darkDrawables : drawables;
  let drawable = cache.get(el);
  if (!drawable) {
    const options = roughOptions(el, theme);
    const { generator } = roughCanvas;
    drawable =
      el.round && el.type !== 'ellipse'
        ? // ends kept where they are, or the sloppier lines leave gaps between the sides and the curves
          generator.path(roundedPath(el), { ...options, preserveVertices: true })
        : el.type === 'ellipse'
          ? generator.ellipse(el.w / 2, el.h / 2, el.w, el.h, options)
          : el.type === 'diamond'
            ? generator.polygon(diamondPoints(el), options)
            : generator.rectangle(0, 0, el.w, el.h, options);
    cache.set(el, drawable);
  }
  roughCanvas.draw(drawable);
}

/** how wide a line of words may be, which is narrower where the sides of a shape lean in */
function roomFor(el: SketchElement) {
  if (el.type === 'ellipse') return el.w * 0.75;
  if (el.type === 'diamond') return el.w * 0.55;
  return el.w - (el.type === 'note' ? 24 : 16);
}

function wrap(ctx: CanvasRenderingContext2D, el: SketchElement) {
  let wrapped = lines.get(el);
  if (wrapped) return wrapped;
  wrapped = [];
  for (const paragraph of (el.text ?? '').split('\n')) {
    let line = '';
    for (const word of paragraph.split(' ')) {
      const longer = line ? `${line} ${word}` : word;
      if (line && ctx.measureText(longer).width > roomFor(el)) {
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
  const writing = el.type === 'note' || el.type === 'text' ? writingOf(el) : undefined;
  ctx.font = writing ? canvasFont(writing) : FONT;
  const height = writing?.line ?? LINE_HEIGHT;
  ctx.fillStyle = color;
  ctx.textBaseline = 'top';
  const centered = ['rect', 'ellipse', 'diamond', 'note'].includes(el.type);
  const align = el.align ?? (centered ? 'center' : 'start');
  ctx.textAlign = align;
  const wrapped = wrap(ctx, el);
  const room = el.h - wrapped.length * height;
  let top = centered ? room / 2 + 2 : 2;
  // text fills its box, where a note keeps clear of its edges
  const pad = el.type === 'note' ? 12 : 0;
  const atRight = (align === 'start') === (ctx.direction === 'rtl');
  const left = align === 'center' ? el.w / 2 : atRight ? el.w - pad : pad;
  if (el.valign) top = el.valign === 'top' ? 10 : room - 8;
  wrapped.forEach((line, i) => ctx.fillText(line, left, top + i * height));
}

/** how tall a text is once wrapped to its width */
export function textHeight(el: SketchElement) {
  const ctx = document.createElement('canvas').getContext('2d')!;
  const writing = writingOf(el);
  ctx.font = canvasFont(writing);
  return Math.max(24, wrap(ctx, el).length * writing.line + 4);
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
  ctx.fillStyle = noteColors(el, theme.name).fill;
  ctx.beginPath();
  ctx.roundRect(0, 0, el.w, el.h, 2);
  ctx.fill();
}

/** how far back a head reaches from its tip, and how far to each side */
const HEAD = 12;

/** the corners of a head at the tip of a line that comes from `from`, in the order they are joined */
function headShape(head: ArrowHead, tip: Point, from: Point): Point[] {
  const angle = Math.atan2(tip.y - from.y, tip.x - from.x);
  const at = (back: number, side: number) => ({
    x: tip.x - back * Math.cos(angle) + side * Math.sin(angle),
    y: tip.y - back * Math.sin(angle) - side * Math.cos(angle),
  });
  const barbs = [at(HEAD * Math.cos(0.45), HEAD * Math.sin(0.45)), at(HEAD * Math.cos(0.45), -HEAD * Math.sin(0.45))];
  if (head === 'arrow') return [barbs[0], tip, barbs[1]];
  if (head === 'bar') return [at(0, 7), at(0, -7)];
  if (head.startsWith('triangle')) return [tip, barbs[0], barbs[1]];
  if (head.startsWith('diamond')) return [tip, at(8, 5), at(16, 0), at(8, -5)];
  // a circle, by its middle
  return [at(5, 0)];
}

function drawHead(
  ctx: CanvasRenderingContext2D,
  roughCanvas: RoughCanvas,
  el: SketchElement,
  head: ArrowHead,
  [tip, from]: [Point, Point],
  theme: Theme,
) {
  const shape = headShape(head, tip, from);
  const round = head.startsWith('circle');
  const closed = round || head.startsWith('triangle') || head.startsWith('diamond');
  const trace = () => {
    ctx.beginPath();
    if (round) ctx.arc(shape[0].x, shape[0].y, 5, 0, Math.PI * 2);
    else {
      shape.forEach((p, i) => (i ? ctx.lineTo(p.x, p.y) : ctx.moveTo(p.x, p.y)));
      if (closed) ctx.closePath();
    }
  };
  if (closed) {
    // an outlined head is filled with the canvas, to hide the line running into it
    ctx.fillStyle = head.endsWith('_outline') ? theme.background : inkOf(el, theme);
    trace();
    ctx.fill();
  }
  if (el.style !== 'clean') {
    // a head stays whole
    const options = { ...lineOptions(el, theme), strokeLineDash: undefined };
    if (round) roughCanvas.circle(shape[0].x, shape[0].y, 10, options);
    else {
      (closed ? [...shape, shape[0]] : shape)
        .slice(1)
        .forEach((p, i) => roughCanvas.line(shape[i].x, shape[i].y, p.x, p.y, options));
    }
    return;
  }
  trace();
  ctx.stroke();
}

const lineOptions = (el: SketchElement, theme: Theme): Options => ({
  ...roughOptions(el, theme),
  roughness: el.style === 'cartoon' ? 2.2 : 0.8,
});

// a line or an arrow, which is one with heads. Nothing of it is kept: its ends move with the shapes they are on
function drawArrow(
  ctx: CanvasRenderingContext2D,
  roughCanvas: RoughCanvas,
  el: SketchElement,
  byId: Map<string, SketchElement>,
  theme: Theme,
) {
  const path = arrowPath(el, byId);
  const curved = el.arrowType === 'curved' && path.length > 2;
  ctx.strokeStyle = inkOf(el, theme);
  ctx.lineWidth = lineWidth(el);
  ctx.lineCap = 'round';
  if (el.style !== 'clean') {
    const options = lineOptions(el, theme);
    if (curved) {
      const d = curveThrough(path).map(
        ({ pull, draw, end }) => `C ${pull.x} ${pull.y} ${draw.x} ${draw.y} ${end.x} ${end.y}`,
      );
      roughCanvas.path(`M ${path[0].x} ${path[0].y} ${d.join(' ')}`, { ...options, preserveVertices: true });
    } else path.slice(1).forEach((b, i) => roughCanvas.line(path[i].x, path[i].y, b.x, b.y, options));
  } else {
    ctx.setLineDash(dashes(el));
    ctx.beginPath();
    ctx.moveTo(path[0].x, path[0].y);
    if (curved) {
      for (const { pull, draw, end } of curveThrough(path)) {
        ctx.bezierCurveTo(pull.x, pull.y, draw.x, draw.y, end.x, end.y);
      }
    } else path.slice(1).forEach(p => ctx.lineTo(p.x, p.y));
    ctx.stroke();
    ctx.setLineDash([]);
  }
  if (el.type !== 'arrow') return;
  // the way the line arrives at each end
  const drawn = linePath(el, byId);
  const [start, end] = [el.startHead, el.endHead ?? 'arrow'];
  if (start) drawHead(ctx, roughCanvas, el, start, [drawn[0], drawn[1]], theme);
  if (end !== 'none') drawHead(ctx, roughCanvas, el, end, [drawn[drawn.length - 1], drawn[drawn.length - 2]], theme);
}

export function drawElement(
  ctx: CanvasRenderingContext2D,
  roughCanvas: RoughCanvas,
  el: SketchElement,
  byId: Map<string, SketchElement>,
  theme: Theme,
) {
  ctx.save();
  ctx.globalAlpha = (el.opacity ?? 100) / 100;
  if (isLinear(el)) drawArrow(ctx, roughCanvas, el, byId, theme);
  else drawBox(ctx, roughCanvas, el, theme);
  ctx.restore();
  if (el.link) drawLinkMark(ctx, linkMark(el, byId), theme);
}

function drawBox(ctx: CanvasRenderingContext2D, roughCanvas: RoughCanvas, el: SketchElement, theme: Theme) {
  const c = center(el);
  ctx.translate(c.x, c.y);
  ctx.rotate(el.angle);
  ctx.translate(-el.w / 2, -el.h / 2);
  if (el.type === 'draw') {
    if (el.fill && isClosed(el)) {
      const points = el.points!;
      const loop = pathOf(points.reduce((d, n, i) => `${d}${i % 2 ? '' : i ? ' L' : 'M'} ${n}`, ''));
      ctx.fillStyle = shades(el.fill, theme.name).fill;
      ctx.fill(loop);
    }
    ctx.fillStyle = inkOf(el, theme);
    ctx.fill(strokePath(el));
  } else if (el.type === 'note') {
    drawNote(ctx, el, theme);
  } else if (el.type === 'frame') {
    drawFrame(ctx, el, theme);
  } else if (el.type === 'image') {
    drawPicture(ctx, el, theme);
  } else if (el.type !== 'text') {
    if (el.fill) {
      ctx.fillStyle = shades(el.fill, theme.name).fill;
      ctx.fill(outline(el));
    }
    if (el.style !== 'clean') sketchyShape(roughCanvas, el, theme);
    else {
      ctx.strokeStyle = inkOf(el, theme);
      ctx.lineWidth = lineWidth(el);
      ctx.lineCap = 'round';
      ctx.setLineDash(dashes(el));
      ctx.stroke(outline(el));
      ctx.setLineDash([]);
    }
  }
  if (el.type !== 'frame') drawText(ctx, el, wordsOf(el, theme));
}

/** an arrow out of a box, which is pressed to open the link */
function drawLinkMark(ctx: CanvasRenderingContext2D, at: Point, theme: Theme) {
  ctx.save();
  ctx.translate(at.x, at.y);
  ctx.fillStyle = theme.background;
  ctx.strokeStyle = '#3b82f6';
  ctx.lineWidth = 1.5;
  ctx.beginPath();
  ctx.arc(0, 0, 9, 0, Math.PI * 2);
  ctx.fill();
  ctx.stroke();
  ctx.stroke(pathOf('M -4 4 L 4 -4 M -1 -4 L 4 -4 L 4 1'));
  ctx.restore();
}

function drawPicture(ctx: CanvasRenderingContext2D, el: SketchElement, theme: Theme) {
  const picture = theme.picture?.(el.image!);
  if (picture) return ctx.drawImage(picture, 0, 0, el.w, el.h);
  // where it will be, or where one that is gone was
  ctx.strokeStyle = '#9ca3af';
  ctx.lineWidth = 1;
  ctx.stroke(pathOf(`M 0 0 H ${el.w} V ${el.h} H 0 Z M 0 0 L ${el.w} ${el.h} M 0 ${el.h} L ${el.w} 0`));
}

/** a thin box with its name inside the top, around a part of the board */
function drawFrame(ctx: CanvasRenderingContext2D, el: SketchElement, theme: Theme) {
  ctx.strokeStyle = inkOf(el, theme);
  ctx.lineWidth = 1;
  ctx.setLineDash([6, 4]);
  ctx.strokeRect(0, 0, el.w, el.h);
  ctx.setLineDash([]);
  if (!el.text) return;
  ctx.font = `600 ${FONT}`;
  ctx.fillStyle = inkOf(el, theme);
  ctx.textBaseline = 'top';
  ctx.textAlign = 'start';
  ctx.fillText(el.text.split('\n')[0], ctx.direction === 'rtl' ? el.w - 8 : 8, 6, Math.max(el.w - 16, 1));
}

export const roughFor = (canvas: HTMLCanvasElement) => rough.canvas(canvas);

/** what a canvas may be colored, apart from the page behind it */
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

export { canvasColors };
