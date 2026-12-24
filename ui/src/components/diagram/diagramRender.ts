// Draws a diagram as SVG markup. The editor, the thumbnails and the downloads all use it, so what is downloaded is
// what was drawn. Everything written into the markup is a number, a color from the palette or escaped text.
import type { DiagramColor, DiagramData, DiagramEdge, DiagramNode, DiagramNodeType } from '../../types/diagram';

export type DiagramTheme = 'light' | 'dark';

// the hues of Story Mapping, plus the plain one
export const nodeColors: DiagramColor[] = [
  'default',
  'gray',
  'red',
  'orange',
  'yellow',
  'green',
  'teal',
  'blue',
  'indigo',
  'purple',
  'pink',
];

export const fontSizes = [10, 12, 14, 18, 24, 32];
export const FONT_SIZE = 14;

/** the next size up or down, staying at the last */
export function stepFontSize(size: number | undefined, by: 1 | -1): number {
  const current = size ?? FONT_SIZE;
  const next = by > 0 ? fontSizes.find(s => s > current) : fontSizes.findLast(s => s < current);

  return next ?? current;
}

/** the shapes offered, grouped as the palette shows them, with the size each starts at */
export const shapeGroups: { id: 'basic' | 'software' | 'infrastructure'; types: DiagramNodeType[] }[] = [
  { id: 'basic', types: ['rectangle', 'rounded', 'ellipse', 'diamond', 'text', 'note', 'group'] },
  { id: 'software', types: ['user', 'browser', 'mobile', 'function', 'container', 'document'] },
  {
    id: 'infrastructure',
    types: ['server', 'database', 'cache', 'queue', 'storage', 'gateway', 'loadbalancer', 'firewall', 'cloud'],
  },
];

const sizes: Partial<Record<DiagramNodeType, [number, number]>> = {
  diamond: [140, 100],
  text: [140, 40],
  note: [140, 120],
  group: [360, 240],
  database: [120, 100],
  cache: [120, 100],
  queue: [160, 80],
  storage: [120, 100],
  cloud: [180, 110],
  mobile: [80, 140],
  browser: [180, 120],
  user: [80, 100],
  document: [120, 100],
  loadbalancer: [140, 100],
  gateway: [150, 90],
};

export const defaultSize = (type: DiagramNodeType): [number, number] => sizes[type] ?? [160, 80];

const palette: Record<DiagramTheme, Record<DiagramColor, { fill: string; stroke: string }>> = {
  light: {
    default: { fill: '#ffffff', stroke: '#374151' },
    gray: { fill: '#f3f4f6', stroke: '#6b7280' },
    red: { fill: '#fee2e2', stroke: '#b91c1c' },
    orange: { fill: '#ffedd5', stroke: '#c2410c' },
    yellow: { fill: '#fef9c3', stroke: '#a16207' },
    green: { fill: '#dcfce7', stroke: '#15803d' },
    teal: { fill: '#ccfbf1', stroke: '#0f766e' },
    blue: { fill: '#dbeafe', stroke: '#1d4ed8' },
    indigo: { fill: '#e0e7ff', stroke: '#4338ca' },
    purple: { fill: '#f3e8ff', stroke: '#7e22ce' },
    pink: { fill: '#fce7f3', stroke: '#be185d' },
  },
  dark: {
    default: { fill: '#1f2937', stroke: '#d1d5db' },
    gray: { fill: '#374151', stroke: '#9ca3af' },
    red: { fill: '#450a0a', stroke: '#f87171' },
    orange: { fill: '#431407', stroke: '#fb923c' },
    yellow: { fill: '#422006', stroke: '#facc15' },
    green: { fill: '#052e16', stroke: '#4ade80' },
    teal: { fill: '#042f2e', stroke: '#2dd4bf' },
    blue: { fill: '#172554', stroke: '#60a5fa' },
    indigo: { fill: '#1e1b4b', stroke: '#818cf8' },
    purple: { fill: '#3b0764', stroke: '#c084fc' },
    pink: { fill: '#500724', stroke: '#f472b6' },
  },
};

export const swatch = (color: DiagramColor, theme: DiagramTheme) => palette[theme][color];

const ink: Record<DiagramTheme, string> = { light: '#111827', dark: '#f9fafb' };
export const background: Record<DiagramTheme, string> = { light: '#ffffff', dark: '#111827' };
const FONT = 'ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif';
const lineHeight = (size: number) => Math.round(size * 1.3);
// about the width of a character, close enough to wrap by without measuring
const charWidth = (size: number) => size * 0.56;

/** the color of words and lines, which is the palette's stronger shade unless it is the plain one */
export const inkColor = (color: DiagramColor | undefined, theme: DiagramTheme) =>
  !color || color === 'default' ? ink[theme] : (palette[theme][color] ?? palette[theme].default).stroke;
export const lineColor = (color: DiagramColor | undefined, theme: DiagramTheme) =>
  (palette[theme][color ?? 'default'] ?? palette[theme].default).stroke;

const escape = (text: string) =>
  text
    // characters XML can't hold would stop a download from opening
    // oxlint-disable-next-line no-control-regex
    .replace(/[\u0000-\u0008\u000b\u000c\u000e-\u001f\ufffe\uffff]/g, '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');

const num = (value: number) => Math.round(value * 100) / 100;

/** breaks text into lines no wider than the space, and words that are wider than it */
export function wrapText(text: string, width: number, size = FONT_SIZE): string[] {
  const max = Math.max(1, Math.floor(width / charWidth(size)));
  const lines: string[] = [];
  for (const paragraph of text.split('\n')) {
    let line = '';
    for (let word of paragraph.split(/\s+/).filter(Boolean)) {
      while (word.length > max) {
        if (line) {
          lines.push(line);
          line = '';
        }
        lines.push(word.slice(0, max));
        word = word.slice(max);
      }
      if (line && line.length + word.length + 1 > max) {
        lines.push(line);
        line = word;
      } else {
        line = line ? `${line} ${word}` : word;
      }
    }
    lines.push(line);
  }

  return lines;
}

interface TextStyle {
  size: number;
  color: string;
}

function label(text: string, cx: number, cy: number, width: number, style: TextStyle, anchor = 'middle') {
  if (!text) {
    return '';
  }
  const lines = wrapText(text, width, style.size);
  const step = lineHeight(style.size);
  const top = cy - ((lines.length - 1) * step) / 2;
  const spans = lines
    .map((line, i) => `<tspan x="${num(cx)}" y="${num(top + i * step)}">${escape(line)}</tspan>`)
    .join('');

  return (
    `<text text-anchor="${anchor}" dominant-baseline="central" font-family="${FONT}" font-size="${style.size}" ` +
    `fill="${style.color}">${spans}</text>`
  );
}

interface Drawing {
  shape: string;
  /** where the label goes, within the shape, and the height there is for it */
  text?: [cx: number, cy: number, width: number, room: number];
}

function draw(type: DiagramNodeType, w: number, h: number, size = FONT_SIZE): Drawing {
  const n = num;
  const rect = (x: number, y: number, width: number, height: number, r = 0, extra = '') =>
    `<rect x="${n(x)}" y="${n(y)}" width="${n(width)}" height="${n(height)}" rx="${n(r)}" ${extra}/>`;
  const path = (d: string, extra = '') => `<path d="${d}" ${extra}/>`;
  const line = (d: string) => path(d, 'fill="none"');
  const circle = (cx: number, cy: number, r: number) => `<circle cx="${n(cx)}" cy="${n(cy)}" r="${n(r)}"/>`;
  // an upright cylinder, the depth of its ends following its height
  const cylinder = () => {
    const d = Math.min(h * 0.14, 16);
    return {
      d,
      shape:
        path(
          `M0 ${n(d)}C0 ${n(-d / 3)} ${n(w)} ${n(-d / 3)} ${n(w)} ${n(d)}V${n(h - d)}` +
            `C${n(w)} ${n(h + d / 3)} 0 ${n(h + d / 3)} 0 ${n(h - d)}Z`,
        ) + line(`M0 ${n(d)}C0 ${n(d * 2.3)} ${n(w)} ${n(d * 2.3)} ${n(w)} ${n(d)}`),
    };
  };

  switch (type) {
    case 'rectangle':
      return { shape: rect(0, 0, w, h), text: [w / 2, h / 2, w - 12, h - 8] };
    case 'rounded':
      return { shape: rect(0, 0, w, h, Math.min(16, h / 4)), text: [w / 2, h / 2, w - 16, h - 8] };
    case 'ellipse':
      return {
        shape: `<ellipse cx="${n(w / 2)}" cy="${n(h / 2)}" rx="${n(w / 2)}" ry="${n(h / 2)}"/>`,
        text: [w / 2, h / 2, w * 0.75, h * 0.7],
      };
    case 'diamond':
      return {
        shape: path(`M${n(w / 2)} 0L${n(w)} ${n(h / 2)}L${n(w / 2)} ${n(h)}L0 ${n(h / 2)}Z`),
        text: [w / 2, h / 2, w * 0.6, h * 0.55],
      };
    case 'text':
      // nothing to see, but something to take hold of
      return { shape: rect(0, 0, w, h, 0, 'fill="transparent" stroke="none"'), text: [w / 2, h / 2, w, h] };
    case 'note': {
      const f = Math.min(18, w / 4, h / 4);
      return {
        shape:
          path(`M0 0H${n(w)}V${n(h - f)}L${n(w - f)} ${n(h)}H0Z`) + line(`M${n(w - f)} ${n(h)}V${n(h - f)}H${n(w)}`),
        text: [w / 2, h / 2, w - 16, h - 12],
      };
    }
    case 'group':
      return { shape: rect(0, 0, w, h, 8, 'stroke-dasharray="8 5" fill-opacity="0.35"') };
    case 'database': {
      const { d, shape } = cylinder();
      return { shape, text: [w / 2, (h + d * 1.5) / 2, w - 12, h - d * 2.5] };
    }
    case 'cache': {
      const { d, shape } = cylinder();
      const x = w / 2;
      const y = d * 1.9;
      return {
        shape:
          shape +
          path(
            `M${n(x + 5)} ${n(y)}L${n(x - 7)} ${n(y + 14)}H${n(x)}L${n(x - 5)} ${n(y + 26)}L${n(x + 9)} ${n(y + 10)}H${n(x + 2)}Z`,
          ),
        text: [w / 2, (d * 1.4 + h + 26) / 2, w - 12, h - d * 2.4 - 26],
      };
    }
    case 'queue': {
      const d = Math.min(w * 0.12, 18);
      return {
        shape:
          path(
            `M${n(d)} 0H${n(w - d)}C${n(w + d / 3)} 0 ${n(w + d / 3)} ${n(h)} ${n(w - d)} ${n(h)}H${n(d)}` +
              `C${n(-d / 3)} ${n(h)} ${n(-d / 3)} 0 ${n(d)} 0Z`,
          ) + line(`M${n(w - d)} 0C${n(w - d * 2.3)} 0 ${n(w - d * 2.3)} ${n(h)} ${n(w - d)} ${n(h)}`),
        text: [(w - d) / 2, h / 2, w - d * 3, h - 8],
      };
    }
    case 'storage': {
      const d = Math.min(h * 0.14, 16);
      return {
        shape:
          path(`M0 ${n(d)}L${n(w * 0.12)} ${n(h)}H${n(w * 0.88)}L${n(w)} ${n(d)}Z`) +
          `<ellipse cx="${n(w / 2)}" cy="${n(d)}" rx="${n(w / 2)}" ry="${n(d)}"/>`,
        text: [w / 2, (h + d) / 2, w * 0.7, h - d * 2 - 4],
      };
    }
    case 'server': {
      const slot = [0.25, 0.5, 0.75].map(at => circle(14, h * at, 3) + line(`M24 ${n(h * at)}H36`)).join('');
      return { shape: rect(0, 0, w, h, 4) + slot, text: [(w + 40) / 2, h / 2, w - 52, h - 8] };
    }
    case 'container':
      return {
        shape: rect(0, 0, w, h, 4) + line([0.2, 0.35, 0.65, 0.8].map(at => `M${n(w * at)} 6V${n(h * 0.25)}`).join('')),
        text: [w / 2, h * 0.62, w - 12, h * 0.7],
      };
    case 'function':
      return {
        shape:
          rect(0, 0, w, h, h / 2) +
          `<text x="${n(Math.min(h / 2, 26))}" y="${n(h / 2)}" text-anchor="middle" dominant-baseline="central" ` +
          `font-family="Georgia, serif" font-size="22" stroke="none" fill="currentColor">λ</text>`,
        text: [(w + h / 2) / 2, h / 2, w - h - 8, h - 8],
      };
    case 'gateway': {
      const c = Math.min(w * 0.18, h / 2);
      return {
        shape: path(`M${n(c)} 0H${n(w - c)}L${n(w)} ${n(h / 2)}L${n(w - c)} ${n(h)}H${n(c)}L0 ${n(h / 2)}Z`),
        text: [w / 2, h / 2, w - c * 2, h - 8],
      };
    }
    case 'loadbalancer': {
      const x = w / 2;
      return {
        shape:
          rect(0, 0, w, h, 8) +
          circle(x, 16, 6) +
          line(`M${n(x)} 22V30M${n(x - 24)} 44V36H${n(x + 24)}V44M${n(x)} 30V44`) +
          [-24, 0, 24].map(dx => circle(x + dx, 48, 4)).join(''),
        text: [w / 2, (h + 54) / 2, w - 12, h - 56],
      };
    }
    case 'firewall': {
      const rows = 4;
      const bricks = Array.from({ length: rows }, (_, row) => {
        const y = (h / rows) * row;
        const joints = row % 2 ? [0.25, 0.75] : [0.5];
        return `M0 ${n(y)}H${n(w)}` + joints.map(at => `M${n(w * at)} ${n(y)}V${n(y + h / rows)}`).join('');
      }).join('');
      return {
        shape: rect(0, 0, w, h) + path(bricks, 'fill="none" stroke-opacity="0.35"'),
        text: [w / 2, h / 2, w - 12, h - 8],
      };
    }
    case 'cloud':
      return {
        shape: path(
          `M${n(w * 0.22)} ${n(h * 0.85)}C${n(-w * 0.04)} ${n(h * 0.85)} ${n(-w * 0.02)} ${n(h * 0.38)} ${n(w * 0.2)} ${n(h * 0.4)}` +
            `C${n(w * 0.2)} ${n(h * 0.05)} ${n(w * 0.55)} ${n(-h * 0.05)} ${n(w * 0.66)} ${n(h * 0.25)}` +
            `C${n(w * 0.86)} ${n(h * 0.14)} ${n(w * 1.04)} ${n(h * 0.38)} ${n(w * 0.9)} ${n(h * 0.52)}` +
            `C${n(w * 1.05)} ${n(h * 0.65)} ${n(w * 0.95)} ${n(h * 0.9)} ${n(w * 0.75)} ${n(h * 0.85)}` +
            `C${n(w * 0.62)} ${n(h * 1.02)} ${n(w * 0.36)} ${n(h * 1.02)} ${n(w * 0.22)} ${n(h * 0.85)}Z`,
        ),
        text: [w / 2, h * 0.58, w * 0.65, h * 0.6],
      };
    case 'browser':
      return {
        shape:
          rect(0, 0, w, h, 6) +
          line(`M0 22H${n(w)}M44 11H${n(w - 10)}`) +
          [10, 20, 30].map(x => circle(x, 11, 3)).join(''),
        text: [w / 2, (h + 22) / 2, w - 12, h - 26],
      };
    case 'mobile':
      return {
        shape: rect(0, 0, w, h, 12) + line(`M${n(w * 0.35)} 10H${n(w * 0.65)}`) + circle(w / 2, h - 12, 4),
        text: [w / 2, h / 2, w - 10, h - 40],
      };
    case 'user': {
      const figure = Math.max(30, h - lineHeight(size) - 8);
      const r = figure * 0.2;
      return {
        shape:
          rect(0, 0, w, h, 0, 'fill="transparent" stroke="none"') +
          circle(w / 2, r + 1, r) +
          path(
            `M${n(w / 2 - figure * 0.38)} ${n(figure)}C${n(w / 2 - figure * 0.38)} ${n(figure * 0.3)} ` +
              `${n(w / 2 + figure * 0.38)} ${n(figure * 0.3)} ${n(w / 2 + figure * 0.38)} ${n(figure)}Z`,
          ),
        text: [w / 2, h - lineHeight(size) / 2, w + 40, lineHeight(size)],
      };
    }
    case 'document':
      return {
        shape: path(
          `M0 0H${n(w)}V${n(h * 0.86)}C${n(w * 0.7)} ${n(h * 0.68)} ${n(w * 0.3)} ${n(h * 1.1)} 0 ${n(h * 0.9)}Z`,
        ),
        text: [w / 2, h * 0.45, w - 12, h * 0.65],
      };
  }
}

export function nodeMarkup(node: DiagramNode, theme: DiagramTheme): string {
  const { fill, stroke } = palette[theme][node.color] ?? palette[theme].default;
  const style = { size: node.fontSize || FONT_SIZE, color: inkColor(node.textColor, theme) };
  const { shape, text } = draw(node.type, node.w, node.h, style.size);
  let words = text ? label(node.text, text[0], text[1], text[2], style) : '';
  if (node.type === 'group' && node.text) {
    const lines = wrapText(node.text, node.w - 24, style.size);
    const middle = style.size + 2 + ((lines.length - 1) * lineHeight(style.size)) / 2;
    words = label(node.text, 12, middle, node.w - 24, style, 'start');
  }

  return (
    `<g transform="translate(${num(node.x)} ${num(node.y)})" direction="ltr">` +
    `<g fill="${fill}" stroke="${stroke}" color="${stroke}" stroke-width="1.75" stroke-linejoin="round">${shape}</g>` +
    `${words}</g>`
  );
}

/** the shape made large enough to hold its label. It never shrinks, so a size chosen by hand is kept. */
export function fitNode(node: DiagramNode): DiagramNode {
  // these hold their labels at the edge, not inside
  if (!node.text || node.type === 'group' || node.type === 'user') {
    return node;
  }
  const size = node.fontSize || FONT_SIZE;
  let { w, h } = node;
  for (let tries = 0; tries < 200; tries++) {
    const [, , width, room] = draw(node.type, w, h, size).text!;
    if (wrapText(node.text, width, size).length * lineHeight(size) <= room) {
      break;
    }
    // a function's ends widen with its height, so only width makes room in it
    if (node.type === 'function') w += 10;
    else h += 10;
  }

  return w === node.w && h === node.h ? node : { ...node, w, h };
}

type Point = [number, number];

/** the points a connector runs through, from the side of one shape to the facing side of the other */
export function edgePoints(edge: Pick<DiagramEdge, 'route'>, from: DiagramNode, to: DiagramNode): Point[] {
  const dx = to.x + to.w / 2 - (from.x + from.w / 2);
  const dy = to.y + to.h / 2 - (from.y + from.h / 2);
  const across = Math.abs(dx) / (from.w + to.w) > Math.abs(dy) / (from.h + to.h);
  const start: Point = across
    ? [from.x + (dx > 0 ? from.w : 0), from.y + from.h / 2]
    : [from.x + from.w / 2, from.y + (dy > 0 ? from.h : 0)];
  const end: Point = across
    ? [to.x + (dx > 0 ? 0 : to.w), to.y + to.h / 2]
    : [to.x + to.w / 2, to.y + (dy > 0 ? 0 : to.h)];
  if (edge.route !== 'elbow') {
    return [start, end];
  }
  if (across) {
    const middle = (start[0] + end[0]) / 2;
    return [start, [middle, start[1]], [middle, end[1]], end];
  }
  const middle = (start[1] + end[1]) / 2;

  return [start, [start[0], middle], [end[0], middle], end];
}

/** the point halfway along the line */
function halfway(points: Point[]): Point {
  const lengths = points.slice(1).map((p, i) => Math.hypot(p[0] - points[i][0], p[1] - points[i][1]));
  let left = lengths.reduce((sum, length) => sum + length, 0) / 2;
  for (let i = 0; i < lengths.length; i++) {
    if (left <= lengths[i] && lengths[i] > 0) {
      const at = left / lengths[i];
      return [
        points[i][0] + (points[i + 1][0] - points[i][0]) * at,
        points[i][1] + (points[i + 1][1] - points[i][1]) * at,
      ];
    }
    left -= lengths[i];
  }

  return points[0];
}

// a head drawn as a shape of its own, which every program that opens the file shows
function arrowhead(tip: Point, from: Point, color: string) {
  const angle = Math.atan2(tip[1] - from[1], tip[0] - from[0]);
  const wing = (turn: number) =>
    `${num(tip[0] - 11 * Math.cos(angle + turn))} ${num(tip[1] - 11 * Math.sin(angle + turn))}`;

  return `<path d="M${num(tip[0])} ${num(tip[1])}L${wing(0.42)}L${wing(-0.42)}Z" fill="${color}"/>`;
}

export const pointsPath = (points: Point[]) =>
  points.map((p, i) => `${i ? 'L' : 'M'}${num(p[0])} ${num(p[1])}`).join('');

export function edgeMarkup(edge: DiagramEdge, from: DiagramNode, to: DiagramNode, theme: DiagramTheme): string {
  const color = lineColor(edge.color, theme);
  const points = edgePoints(edge, from, to);
  // an elbow's last leg can have no length, so the heads follow the last that does
  const legs = points.filter((p, i) => !i || p[0] !== points[i - 1][0] || p[1] !== points[i - 1][1]);
  let markup =
    `<path d="${pointsPath(points)}" fill="none" stroke="${color}" stroke-width="1.75"` +
    `${edge.dashed ? ' stroke-dasharray="7 5"' : ''}/>`;
  if (legs.length > 1) {
    if (edge.arrows !== 'none') {
      markup += arrowhead(legs[legs.length - 1], legs[legs.length - 2], color);
    }
    if (edge.arrows === 'both') {
      markup += arrowhead(legs[0], legs[1], color);
    }
  }

  return markup;
}

/** a connector's label, drawn over every shape so that a short connector's can still be read */
export function edgeLabelMarkup(edge: DiagramEdge, from: DiagramNode, to: DiagramNode, theme: DiagramTheme): string {
  if (!edge.text) {
    return '';
  }
  const [x, y] = halfway(edgePoints(edge, from, to));
  const style = { size: edge.fontSize || FONT_SIZE, color: inkColor(edge.textColor, theme) };
  const space = (160 * style.size) / FONT_SIZE;
  const lines = wrapText(edge.text, space, style.size);
  const width = Math.max(...lines.map(line => line.length)) * charWidth(style.size) + 10;
  const height = lines.length * lineHeight(style.size) + 2;

  return (
    `<rect x="${num(x - width / 2)}" y="${num(y - height / 2)}" width="${num(width)}" height="${num(height)}" ` +
    `rx="4" fill="${background[theme]}"/>` +
    label(edge.text, x, y, space, style)
  );
}

/** groups lie under the connectors, everything else over them */
export function layers(data: DiagramData) {
  return {
    groups: data.nodes.filter(node => node.type === 'group'),
    shapes: data.nodes.filter(node => node.type !== 'group'),
  };
}

/** the box around everything drawn */
export function bounds(data: DiagramData) {
  if (!data.nodes.length) {
    return { x: 0, y: 0, w: 320, h: 200 };
  }
  const xs = data.nodes.flatMap(node => [node.x, node.x + node.w]);
  const ys = data.nodes.flatMap(node => [node.y, node.y + node.h]);
  const x = Math.min(...xs);
  const y = Math.min(...ys);

  return { x, y, w: Math.max(...xs) - x, h: Math.max(...ys) - y };
}

/** the whole diagram as a standalone SVG image */
export function diagramSvg(
  data: DiagramData,
  {
    theme = 'light',
    transparent = false,
    padding = 24,
  }: { theme?: DiagramTheme; transparent?: boolean; padding?: number } = {},
) {
  const box = bounds(data);
  // labels of small shapes and connectors can reach past their boxes
  const x = num(box.x - padding);
  const y = num(box.y - padding);
  const width = Math.ceil(box.w + padding * 2);
  const height = Math.ceil(box.h + padding * 2);
  const byId = new Map(data.nodes.map(node => [node.id, node]));
  const { groups, shapes } = layers(data);
  const connectors = (markup: typeof edgeMarkup) =>
    data.edges
      .map(edge => {
        const from = byId.get(edge.from);
        const to = byId.get(edge.to);
        return from && to ? markup(edge, from, to, theme) : '';
      })
      .join('');
  const fill = transparent
    ? ''
    : `<rect x="${x}" y="${y}" width="${width}" height="${height}" fill="${background[theme]}"/>`;
  const svg =
    `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="${x} ${y} ${width} ${height}">` +
    fill +
    groups.map(node => nodeMarkup(node, theme)).join('') +
    connectors(edgeMarkup) +
    shapes.map(node => nodeMarkup(node, theme)).join('') +
    connectors(edgeLabelMarkup) +
    '</svg>';

  return { svg, width, height };
}
