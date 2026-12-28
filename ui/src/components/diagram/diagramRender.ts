import { canvasColors } from '../global/canvasColors';
import type { CanvasColor } from '../../types/sketchboard';
// Draws a diagram as SVG markup. The editor, the thumbnails and the downloads all use it, so what is downloaded is
// what was drawn. Everything written into the markup is a number, a color from the palette or of strict #rrggbb, or escaped text.
import { borderOf, isHex, readableOn, shades } from './palette';
import { get } from 'svelte/store';
import { HAND, NOTE_TILT, sticky } from './stickyNote';
import LL from '../../i18n/i18n-svelte';
import { hiddenLine, keyRows, parseTable, type TableColumn } from './diagramTable';
import type {
  DiagramColor,
  NamedColor,
  DiagramData,
  DiagramEdge,
  DiagramHead,
  DiagramNode,
  DiagramNodeType,
  DiagramPoint,
  DiagramSide,
} from '../../types/diagram';

export type DiagramTheme = 'light' | 'dark';

// the usual solid colors of C4, which its elements have until another is chosen
const c4: Partial<Record<DiagramNodeType, { fill: string; stroke: string; ink: string }>> = {
  c4Person: { fill: '#08427b', stroke: '#052e56', ink: '#ffffff' },
  c4System: { fill: '#1168bd', stroke: '#0b4884', ink: '#ffffff' },
  c4Container: { fill: '#438dd5', stroke: '#2e6295', ink: '#ffffff' },
  c4Database: { fill: '#438dd5', stroke: '#2e6295', ink: '#ffffff' },
  c4Queue: { fill: '#438dd5', stroke: '#2e6295', ink: '#ffffff' },
  c4Component: { fill: '#85bbf0', stroke: '#5d82a8', ink: '#111827' },
  c4External: { fill: '#999999', stroke: '#6b6b6b', ink: '#ffffff' },
};

export const isC4 = (type: DiagramNodeType) => type.startsWith('c4');

/** the line under a C4 element's name, saying what it is and what it is made with */
function c4Type(node: DiagramNode) {
  const words = get(LL);
  if (node.type === 'c4Boundary') return `[${node.tech || words.diagramShapeC4Boundary()}]`;
  const names: Partial<Record<DiagramNodeType, () => string>> = {
    c4Person: words.diagramShapeC4Person,
    c4System: words.diagramShapeC4System,
    c4Container: words.diagramShapeC4Container,
    c4Database: words.diagramShapeC4Container,
    c4Queue: words.diagramShapeC4Container,
    c4Component: words.diagramShapeC4Component,
    c4External: words.diagramShapeC4External,
  };

  return `[${names[node.type]!()}${node.tech ? `: ${node.tech}` : ''}]`;
}

// the hues of Story Mapping, plus the plain one
export const nodeColors: NamedColor[] = [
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
export const shapeGroups: { id: 'basic' | 'software' | 'infrastructure' | 'c4'; types: DiagramNodeType[] }[] = [
  {
    id: 'basic',
    types: ['card', 'rectangle', 'rounded', 'ellipse', 'diamond', 'text', 'note', 'group', 'swimlane', 'lane'],
  },
  { id: 'software', types: ['user', 'browser', 'mobile', 'function', 'container', 'document', 'table'] },
  {
    id: 'infrastructure',
    types: ['server', 'database', 'cache', 'queue', 'storage', 'gateway', 'loadbalancer', 'firewall', 'cloud'],
  },
  {
    id: 'c4',
    types: ['c4Person', 'c4System', 'c4Container', 'c4Component', 'c4Database', 'c4Queue', 'c4External', 'c4Boundary'],
  },
];

const sizes: Partial<Record<DiagramNodeType, [number, number]>> = {
  diamond: [140, 100],
  card: [200, 100],
  table: [180, 100],
  swimlane: [240, 400],
  lane: [600, 160],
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
  c4Person: [180, 170],
  c4System: [200, 120],
  c4Container: [200, 120],
  c4Component: [200, 120],
  c4External: [200, 120],
  c4Database: [200, 140],
  c4Queue: [220, 110],
  c4Boundary: [440, 320],
};

/** shapes others are placed inside, which move with them and lie under the connectors */
export const isContainer = (type: DiagramNodeType) =>
  type === 'group' || type === 'swimlane' || type === 'lane' || type === 'c4Boundary';

export const headKinds: DiagramHead[] = [
  'none',
  'arrow',
  'open',
  'triangle',
  'diamond',
  'diamondFilled',
  'one',
  'many',
  'oneOrMany',
  'zeroOrOne',
  'zeroOrMany',
];
export const sides: DiagramSide[] = ['top', 'right', 'bottom', 'left'];

export const defaultSize = (type: DiagramNodeType): [number, number] => sizes[type] ?? [160, 80];

export const swatch = (color: DiagramColor, theme: DiagramTheme) => shades(color, theme);

const ink: Record<DiagramTheme, string> = { light: '#111827', dark: '#f9fafb' };
/** the color of the canvas, which shows through where a label or a hollow head covers a line */
export const paperColor = (data: { background?: CanvasColor }, theme: DiagramTheme) =>
  canvasColors[theme][data.background ?? ''] ?? canvasColors[theme][''];
const FONT = 'ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif';
const MONO = 'ui-monospace, SFMono-Regular, Menlo, Consolas, Liberation Mono, monospace';
const muted: Record<DiagramTheme, string> = { light: '#6b7280', dark: '#9ca3af' };
const CAPTION = 11;
const lineHeight = (size: number) => Math.round(size * 1.3);
// about the width of a character, close enough to wrap by without measuring
const charWidth = (size: number) => size * 0.56;

/** the color of words and lines, which is the palette's stronger shade unless it is the plain one */
export const inkColor = (color: DiagramColor | undefined, theme: DiagramTheme) =>
  !color || color === 'default' ? ink[theme] : shades(color, theme).stroke;
export const lineColor = (color: DiagramColor | undefined, theme: DiagramTheme) => shades(color, theme).stroke;

// shapes that show their color in their border, having no fill or a faint one
const bordered: DiagramNodeType[] = ['group', 'c4Boundary', 'swimlane', 'lane'];

/** the colors a shape is filled and bordered in */
function paintOf(node: DiagramNode, theme: DiagramTheme) {
  let { fill, stroke } = shades(node.color, theme);
  // where there is no solid fill to stand out from, the border is the color itself
  if (isHex(node.color) && !bordered.includes(node.type)) stroke = borderOf(node.color);
  if (node.type === 'note' && node.color === 'default') fill = sticky[theme].fill;
  if (node.color === 'default' && c4[node.type]) ({ fill, stroke } = c4[node.type]!);
  if (node.strokeColor) stroke = lineColor(node.strokeColor, theme);

  return { fill, stroke };
}

// shapes whose words are beside their fill, or over one faint enough to show the canvas through
const unfilled: DiagramNodeType[] = ['text', 'user', 'image', ...bordered];

/** the text color chosen for a shape, the usual one being none */
const chosenText = (node: DiagramNode) => (node.textColor === 'default' ? undefined : node.textColor);

/** black or white for words on a shape filled in a custom color, nothing for other shapes */
const onFill = (node: DiagramNode) =>
  isHex(node.color) && !unfilled.includes(node.type) ? readableOn(node.color) : undefined;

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
  font?: string;
  bold?: boolean;
  italic?: boolean;
  spacing?: number;
}

/** one line of text from its left end */
function line(text: string, x: number, y: number, style: TextStyle, anchor = 'start') {
  return (
    `<text x="${num(x)}" y="${num(y)}" text-anchor="${anchor}" dominant-baseline="central" ` +
    `font-family="${style.font ?? FONT}" font-size="${style.size}" fill="${style.color}"` +
    `${style.bold ? ' font-weight="700"' : ''}${style.italic ? ' font-style="italic"' : ''}` +
    `${style.spacing ? ` letter-spacing="${style.spacing}"` : ''}>${escape(text)}</text>`
  );
}

/** as much of a line as fits the width */
function clip(text: string, width: number, size: number) {
  const max = Math.max(1, Math.floor(width / charWidth(size)));

  return text.length > max ? `${text.slice(0, Math.max(1, max - 1))}…` : text;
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
    `<text text-anchor="${anchor}" dominant-baseline="central" font-family="${style.font ?? FONT}" font-size="${style.size}" ` +
    `fill="${style.color}"${style.italic ? ' font-style="italic"' : ''}>${spans}</text>`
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
  const stroke = (d: string) => path(d, 'fill="none"');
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
        ) + stroke(`M0 ${n(d)}C0 ${n(d * 2.3)} ${n(w)} ${n(d * 2.3)} ${n(w)} ${n(d)}`),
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
    case 'note':
      // the shadow sits under it, and the handwriting is wider than print
      return {
        shape:
          rect(3, 4, w, h, 2, 'fill="#000000" fill-opacity="0.12" stroke="none"') +
          rect(0, 0, w, h, 2, 'stroke="none"'),
        text: [w / 2, h / 2, w - 24, h - 12],
      };
    case 'group':
      return { shape: rect(0, 0, w, h, 12, 'stroke-dasharray="7 6" stroke-width="1.25" fill="none"') };
    case 'swimlane':
      return { shape: rect(0, 0, w, h, 8, 'fill-opacity="0.25"') + path(`M0 34H${n(w)}`, 'fill="none"') };
    case 'lane':
      return { shape: rect(0, 0, w, h, 8, 'fill-opacity="0.25"') + path(`M34 0V${n(h)}`, 'fill="none"') };
    case 'c4Person': {
      const r = Math.min(w * 0.18, h * 0.18, 30);
      const top = r * 1.7;
      return {
        shape: rect(0, top, w, h - top, 24) + circle(w / 2, r + 1, r),
        text: [w / 2, (top + r * 0.3 + h) / 2, w - 24, h - top - r * 0.3 - 12],
      };
    }
    case 'c4System':
    case 'c4Container':
    case 'c4Component':
    case 'c4External':
      return { shape: rect(0, 0, w, h, 8), text: [w / 2, h / 2, w - 24, h - 16] };
    case 'c4Database': {
      const { d, shape } = cylinder();
      return { shape, text: [w / 2, (h + d * 1.5) / 2, w - 24, h - d * 3] };
    }
    case 'c4Queue': {
      const d = Math.min(w * 0.12, 18);
      return { ...draw('queue', w, h, size), text: [(w - d) / 2, h / 2, w - d * 3, h - 12] };
    }
    case 'c4Boundary':
      return { shape: rect(0, 0, w, h, 4, 'stroke-dasharray="10 6" stroke-width="1.5" fill="none"') };
    case 'card':
      return { shape: rect(0, 0, w, h, 12), text: [w / 2, h / 2, w - 40, h - 16] };
    case 'table':
      return { shape: rect(0, 0, w, h, 6), text: [w / 2, h / 2, w - 20, h] };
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
          ) + stroke(`M${n(w - d)} 0C${n(w - d * 2.3)} 0 ${n(w - d * 2.3)} ${n(h)} ${n(w - d)} ${n(h)}`),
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
      const slot = [0.25, 0.5, 0.75].map(at => circle(14, h * at, 3) + stroke(`M24 ${n(h * at)}H36`)).join('');
      return { shape: rect(0, 0, w, h, 4) + slot, text: [(w + 40) / 2, h / 2, w - 52, h - 8] };
    }
    case 'container':
      return {
        shape:
          rect(0, 0, w, h, 4) + stroke([0.2, 0.35, 0.65, 0.8].map(at => `M${n(w * at)} 6V${n(h * 0.25)}`).join('')),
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
          stroke(`M${n(x)} 22V30M${n(x - 24)} 44V36H${n(x + 24)}V44M${n(x)} 30V44`) +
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
          stroke(`M0 22H${n(w)}M44 11H${n(w - 10)}`) +
          [10, 20, 30].map(x => circle(x, 11, 3)).join(''),
        text: [w / 2, (h + 22) / 2, w - 12, h - 26],
      };
    case 'mobile':
      return {
        shape: rect(0, 0, w, h, 12) + stroke(`M${n(w * 0.35)} 10H${n(w * 0.65)}`) + circle(w / 2, h - 12, 4),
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
    case 'image':
      // what it shows is put over this, which takes hold of the shape and is its placeholder
      return {
        shape: rect(0, 0, w, h, 4, 'fill="transparent" stroke="none"'),
        text: [w / 2, h - lineHeight(size) / 2 - 2, w - 8, lineHeight(size)],
      };
    case 'document':
      return {
        shape: path(
          `M0 0H${n(w)}V${n(h * 0.86)}C${n(w * 0.7)} ${n(h * 0.68)} ${n(w * 0.3)} ${n(h * 1.1)} 0 ${n(h * 0.9)}Z`,
        ),
        text: [w / 2, h * 0.45, w - 12, h * 0.65],
      };
  }
}

/** the lines of a card: its title, what is said under it, and its caption */
function cardLines(node: DiagramNode, size: number) {
  const [title = '', ...rest] = node.text.split('\n');
  const width = node.w - 40;

  return {
    title: title ? wrapText(title, width / 1.06, size + 2) : [],
    body: rest.length ? wrapText(rest.join('\n'), width, size) : [],
    caption: node.caption ? clip(node.caption.toUpperCase(), width - 8, CAPTION) : '',
  };
}

function cardHeight(node: DiagramNode, size: number) {
  const { title, body, caption } = cardLines(node, size);

  return title.length * lineHeight(size + 2) + body.length * lineHeight(size) + (caption ? 20 : 0) + 32;
}

/** the lines of a C4 element: its name, what it is, and what it does */
function c4Lines(node: DiagramNode, width: number, size: number) {
  return {
    name: node.text ? wrapText(node.text, width / 1.06, size) : [],
    type: wrapText(c4Type(node), width, size - 3),
    description: node.caption ? wrapText(node.caption, width, size - 2) : [],
  };
}

function c4Height({ name, type, description }: ReturnType<typeof c4Lines>, size: number) {
  return (
    name.length * lineHeight(size) +
    type.length * lineHeight(size - 3) +
    (description.length ? 6 + description.length * lineHeight(size - 2) : 0)
  );
}

/** what is written on a C4 element, in the middle of its space */
function c4Words(node: DiagramNode, theme: DiagramTheme, text: NonNullable<Drawing['text']>) {
  // the shapes to choose from have nothing to say
  if (!node.text && !node.tech && !node.caption) return '';
  const size = node.fontSize || FONT_SIZE;
  const chosen = chosenText(node);
  const color = chosen
    ? inkColor(chosen, theme)
    : node.color === 'default'
      ? c4[node.type]!.ink
      : (onFill(node) ?? ink[theme]);
  const [cx, cy, width] = text;
  const rows = c4Lines(node, width, size);
  let y = cy - c4Height(rows, size) / 2;
  let markup = '';
  const write = (lines: string[], style: TextStyle) => {
    for (const row of lines) {
      markup += line(row, cx, y + lineHeight(style.size) / 2, style, 'middle');
      y += lineHeight(style.size);
    }
  };
  write(rows.name, { size, color, bold: true });
  write(rows.type, { size: size - 3, color });
  if (rows.description.length) y += 6;
  write(rows.description, { size: size - 2, color });

  return markup;
}

// the sizes of a table's parts, which fitting and routing go by too
const tableHead = (size: number) => lineHeight(size) + 10;
const tableRowTop = (size: number, row: number) => tableHead(size) + 4 + lineHeight(size) * row;
const monoWidth = (size: number) => size * 0.61;
const TABLE_SIDE = 10;
const TABLE_GAP = 10;
const MARK = 16;

const kindsOf = (column: TableColumn) =>
  [
    column.primary && 'PK',
    column.foreign && 'FK',
    ...column.unique.slice(0, 2),
    column.required && !column.primary && 'NN',
  ].filter((kind): kind is string => !!kind);
const marks = (column: TableColumn) => kindsOf(column).length;

/** the widths of the columns of names, types and key marks of a table's text */
function tableColumnsWidth(text: string, size: number) {
  const { columns } = parseTable(text);
  const longest = (values: string[]) => Math.max(0, ...values.map(v => v.length)) * monoWidth(size);

  return {
    name: longest(columns.map(c => c.name)),
    type: longest(columns.map(c => c.type)),
    marks: Math.max(0, ...columns.map(marks)) * MARK,
  };
}

/** the width that shows every part of a table's text */
function tableWidth(text: string, size: number) {
  const { name, type, marks } = tableColumnsWidth(text, size);
  const title = parseTable(text).name.length * monoWidth(size);
  const row = name + (type && TABLE_GAP + type) + (marks && TABLE_GAP + marks);

  return Math.max(title, row) + TABLE_SIDE * 2;
}

// a key, a link to elsewhere, and a U with the number of what it is unique together with
// on a custom fill, which could hide its own color, a mark is told apart by its drawing alone
function mark(kind: string, x: number, y: number, theme: DiagramTheme, on?: string) {
  const words = get(LL);
  const [title, usual, drawing] =
    kind === 'PK'
      ? [
          words.diagramTablePrimaryKey(),
          theme === 'dark' ? '#facc15' : '#a16207',
          '<circle cx="4" cy="7" r="3"/><path d="M7 7H13M11 7V10M13 7V9.5"/>',
        ]
      : kind === 'FK'
        ? [
            words.diagramTableForeignKey(),
            lineColor('blue', theme),
            '<path d="M6 4.5H4a2.5 2.5 0 0 0 0 5H6M8 4.5H10a2.5 2.5 0 0 1 0 5H8M4.5 7H9.5"/>',
          ]
        : kind === 'NN'
          ? [
              words.diagramTableRequired(),
              theme === 'dark' ? '#f87171' : '#b91c1c',
              '<path d="M7 3.5V10.5M4 5.2L10 8.8M10 5.2L4 8.8"/>',
            ]
          : [words.diagramTableUnique(), muted[theme], ''];
  const color = on ?? usual;
  const inside =
    drawing ||
    `<rect x="0.5" y="1.5" width="13" height="11" rx="3" stroke-width="1"/>` +
      `<text x="7" y="7.5" text-anchor="middle" dominant-baseline="central" font-family="${MONO}" font-size="8" ` +
      `font-weight="700" fill="${color}" stroke="none">U${escape(kind.slice(2))}</text>`;

  return (
    `<g transform="translate(${num(x)} ${num(y - 7)})" fill="none" stroke="${color}" stroke-width="1.5" ` +
    `stroke-linecap="round"><title>${escape(title)}</title>${inside}</g>`
  );
}

/** a table's name, and under it its columns' names, types and keys, each lined up */
function tableWords(node: DiagramNode, theme: DiagramTheme, size: number, color: string) {
  const [title = '', ...lines] = node.text.split('\n');
  const step = lineHeight(size);
  const { stroke } = paintOf(node, theme);
  // a border the color of its fill would not show across it
  const rule = isHex(node.color) && stroke === node.color ? color : stroke;
  const quiet = onFill(node) ?? muted[theme];
  const widths = tableColumnsWidth(node.text, size);
  const room = node.w - TABLE_SIDE * 2 - (widths.marks && TABLE_GAP + widths.marks);
  // names keep their room, up to most of it, and types have what is left
  const nameRoom = widths.type ? Math.min(widths.name, Math.max(room * 0.6, room - TABLE_GAP - widths.type)) : room;
  const clipTo = (text: string, width: number) => {
    const max = Math.max(1, Math.floor(width / monoWidth(size) + 0.01));
    return text.length > max ? `${text.slice(0, Math.max(1, max - 1))}…` : text;
  };
  const columns = new Map(parseTable(node.text).columns.map(c => [c.row, c]));
  let markup = line(
    clip(title, node.w - 20, size),
    node.w / 2,
    tableHead(size) / 2,
    { size, color, bold: true },
    'middle',
  );
  markup += `<path d="M0 ${num(tableHead(size))}H${num(node.w)}" stroke="${rule}" stroke-width="1.25" fill="none"/>`;
  lines.forEach((text, row) => {
    const y = tableRowTop(size, row) + step / 2;
    if (y + step / 2 > node.h) return;
    const column = columns.get(row);
    if (!column) {
      if (hiddenLine.test(text.trim())) markup += line(text.trim(), TABLE_SIDE, y, { size, color: quiet, font: MONO });
      return;
    }
    markup += line(clipTo(column.name, nameRoom), TABLE_SIDE, y, { size, color, font: MONO });
    if (column.type) {
      const x = TABLE_SIDE + nameRoom + TABLE_GAP;
      markup += line(clipTo(column.type, room - nameRoom - TABLE_GAP), x, y, {
        size,
        color: quiet,
        font: MONO,
      });
    }
    const kinds = kindsOf(column);
    kinds.forEach((kind, i) => {
      markup += mark(kind, node.w - TABLE_SIDE + 3 - MARK * (kinds.length - i), y, theme, onFill(node));
    });
  });

  return markup;
}

/** where the rows of a table are, in the drawing, or none of those the table is too small to show */
export function rowBoxes(node: DiagramNode, rows: number[]) {
  const size = node.fontSize || FONT_SIZE;
  const step = lineHeight(size);

  return rows
    .filter(row => tableRowTop(size, row) + step <= node.h)
    .map(row => ({ x: node.x, y: node.y + tableRowTop(size, row), w: node.w, h: step }));
}

/** the row of a table at a height in the drawing */
export function rowAt(node: DiagramNode, y: number) {
  const size = node.fontSize || FONT_SIZE;
  const row = Math.floor((y - node.y - tableRowTop(size, 0)) / lineHeight(size));

  return row >= 0 ? row : undefined;
}

/** the rows each key of a table to itself joins, with the columns referred to and those referring */
export function selfRows(node: DiagramNode) {
  return (node.table?.keys ?? []).map(key => keyRows([key], node.text, node.text));
}

// how far outside its table the first key to itself loops, and each further one
const LOOP = 20;
const LOOP_STEP = 6;
const loopReach = (node: DiagramNode) =>
  node.type === 'table' && node.table?.keys?.length ? LOOP + LOOP_STEP * (node.table.keys.length - 1) : 0;

// a key to the table itself, out of the referring rows and back into those referred to. On the left, as the tables
// referring to this one are usually to its right.
function selfKeys(node: DiagramNode, theme: DiagramTheme) {
  const color = paintOf(node, theme).stroke;
  const middle = (rows: number[]) => {
    const boxes = rowBoxes({ ...node, x: 0, y: 0 }, rows);
    if (!boxes.length || boxes.length !== rows.length) return undefined;
    return (boxes[0].y + boxes[boxes.length - 1].y + boxes[boxes.length - 1].h) / 2;
  };

  return selfRows(node)
    .map(({ from, to }, i) => {
      const [parent, child] = [middle(from), middle(to)];
      if (parent === undefined || child === undefined) return '';
      const x = -(LOOP + LOOP_STEP * i);

      return (
        `<path d="M0 ${num(child)}H${num(x)}V${num(parent)}H0" fill="none" ` +
        `stroke="${color}" stroke-width="1.5" stroke-linejoin="round"/>` +
        head('many', [0, child], [x, child], color, theme) +
        head('one', [0, parent], [x, parent], color, theme)
      );
    })
    .join('');
}

/** what is written on a shape, placed as its kind has it */
function words(node: DiagramNode, theme: DiagramTheme, text: Drawing['text']) {
  const size = node.fontSize || FONT_SIZE;
  const chosen = chosenText(node);
  const color = chosen ? inkColor(chosen, theme) : (onFill(node) ?? ink[theme]);
  const style: TextStyle = { size, color };

  if (node.type === 'c4Boundary') {
    if (!node.text && !node.tech) return '';
    const quiet = chosen ? color : muted[theme];

    return (
      line(clip(node.text.replaceAll('\n', ' '), node.w - 32, size), 16, size + 6, { size, color, bold: true }) +
      line(clip(c4Type(node), node.w - 32, size - 3), 16, size + 6 + lineHeight(size), { size: size - 3, color: quiet })
    );
  }
  if (isC4(node.type)) return c4Words(node, theme, text!);
  if (node.type === 'group') {
    if (!node.text) return '';
    const title: TextStyle = {
      size: size - 1,
      color: chosen ? color : muted[theme],
      font: MONO,
      spacing: 1.5,
    };

    return line(clip(node.text.replaceAll('\n', ' ').toUpperCase(), node.w - 48, size + 2), 24, size + 16, title);
  }
  if (node.type === 'swimlane') {
    return label(clip(node.text.replaceAll('\n', ' '), node.w - 16, size), node.w / 2, 17, node.w * 2, style);
  }
  if (node.type === 'lane') {
    const name = clip(node.text.replaceAll('\n', ' '), node.h - 16, size);

    return name
      ? `<g transform="translate(17 ${num(node.h / 2)}) rotate(-90)">${label(name, 0, 0, node.h * 2, style)}</g>`
      : '';
  }
  if (node.type === 'card') {
    const { title, body, caption } = cardLines(node, size);
    let y = 16 + lineHeight(size + 2) / 2;
    let markup = '';
    for (const row of title) {
      markup += line(row, 22, y, { size: size + 2, color, bold: true });
      y += lineHeight(size + 2);
    }
    for (const row of body) {
      markup += line(row, 22, y, style);
      y += lineHeight(size);
    }
    if (caption) {
      markup += line(caption, 22, y + 4, {
        size: CAPTION,
        color: onFill(node) ?? muted[theme],
        font: MONO,
        spacing: 1,
      });
    }

    return markup;
  }
  if (node.type === 'table') return tableWords(node, theme, size, color);
  if (!text) return '';
  if (node.type === 'note') {
    const written = !chosen && node.color === 'default' ? sticky[theme].ink : color;

    return label(node.text, text[0], text[1], text[2], { size: size + 2, color: written, font: HAND, italic: true });
  }

  return label(node.text, text[0], text[1], text[2], style);
}

// the step a shape is in, on its top left corner
const badge = (step: number, theme: DiagramTheme, paper: string) =>
  `<circle cx="0" cy="0" r="15" fill="${ink[theme]}" stroke="${paper}" stroke-width="2"/>` +
  line(String(step), 0, 0, { size: 13, color: paper, bold: true, font: MONO }, 'middle');

/** what is written in the tag of a linked shape, and the tag's place within the shape */
export function linkTag(node: DiagramNode) {
  // one leading to another diagram says so
  const text = node.link!.type === 'diagram' ? `⤵ ${node.link!.label}` : node.link!.label;
  const name = clip(text, Math.max(60, node.w - 16), CAPTION);
  const width = name.length * CAPTION * 0.62 + 14;

  return { name, x: (node.w - width) / 2, y: node.h - 9, width, height: 18 };
}

// what a shape is tied to, on its bottom edge
function tag(node: DiagramNode, theme: DiagramTheme, paper: string) {
  const { name, x, y, width, height } = linkTag(node);
  const color = lineColor('blue', theme);

  return (
    `<rect x="${num(x)}" y="${num(y)}" width="${num(width)}" height="${height}" rx="9" ` +
    `fill="${paper}" stroke="${color}"/>` +
    line(name, node.w / 2, node.h, { size: CAPTION, color, font: MONO }, 'middle')
  );
}

/** what an image shape shows, above its label: the image, or a mark where there is none */
function picture(node: DiagramNode, theme: DiagramTheme, images: string) {
  const h = Math.max(1, node.h - (node.text ? lineHeight(node.fontSize || FONT_SIZE) + 4 : 0));
  const href = node.src ?? (images && node.image ? `${images}${encodeURIComponent(node.image)}` : '');
  if (href) {
    return `<image href="${escape(href)}" width="${num(node.w)}" height="${num(h)}" preserveAspectRatio="xMidYMid meet"/>`;
  }
  const size = Math.min(node.w, h) / 2;
  const x = node.w / 2 - size / 2;
  const y = h / 2 - size / 2;

  return (
    `<g fill="none" stroke="${muted[theme]}" stroke-width="1.5">` +
    `<rect width="${num(node.w)}" height="${num(h)}" rx="4" stroke-dasharray="6 4"/>` +
    `<path d="M${num(x)} ${num(y + size)}L${num(x + size * 0.35)} ${num(y + size * 0.4)}L${num(x + size * 0.6)} ${num(y + size * 0.75)}` +
    `L${num(x + size * 0.75)} ${num(y + size * 0.55)}L${num(x + size)} ${num(y + size)}Z"/></g>`
  );
}

/** images is where an image shape's picture is fetched from, its ID following */
export function nodeMarkup(
  node: DiagramNode,
  theme: DiagramTheme,
  images = '',
  paper = canvasColors[theme][''],
): string {
  const { fill, stroke } = paintOf(node, theme);
  const { shape, text } = draw(node.type, node.w, node.h, node.fontSize || FONT_SIZE);
  const inside =
    `<g fill="${fill}" stroke="${stroke}" color="${stroke}" stroke-width="1.75" stroke-linejoin="round">${shape}</g>` +
    (node.type === 'image' ? picture(node, theme, images) : '') +
    words(node, theme, text);
  // a sticky note is never quite straight
  const tilted =
    node.type === 'note'
      ? `<g transform="rotate(${NOTE_TILT} ${num(node.w / 2)} ${num(node.h / 2)})">${inside}</g>`
      : inside;

  return (
    `<g transform="translate(${num(node.x)} ${num(node.y)})" direction="ltr">` +
    tilted +
    (node.type === 'table' ? selfKeys(node, theme) : '') +
    (node.link ? tag(node, theme, paper) : '') +
    (node.step ? badge(node.step, theme, paper) : '') +
    '</g>'
  );
}

/** the shape made large enough to hold its label. It never shrinks, so a size chosen by hand is kept. */
export function fitNode(node: DiagramNode): DiagramNode {
  // these hold their labels at the edge, not inside
  if (!node.text || isContainer(node.type) || node.type === 'user' || node.type === 'image') {
    return node;
  }
  const size = node.fontSize || FONT_SIZE;
  let { w, h } = node;
  if (isC4(node.type)) {
    for (let tries = 0; tries < 200; tries++) {
      const [, , width, room] = draw(node.type, w, h, size).text!;
      if (c4Height(c4Lines(node, width, size), size) <= room) break;
      h += 10;
    }

    return h === node.h ? node : { ...node, h };
  }
  if (node.type === 'card') {
    h = Math.max(h, Math.ceil(cardHeight(node, size) / 10) * 10);

    return h === node.h ? node : { ...node, h };
  }
  if (node.type === 'table') {
    const lines = node.text.split('\n');
    w = Math.max(w, Math.ceil(tableWidth(node.text, size) / 10) * 10);
    h = Math.max(h, Math.ceil((lines.length * lineHeight(size) + 20) / 10) * 10);

    return w === node.w && h === node.h ? node : { ...node, w, h };
  }
  for (let tries = 0; tries < 200; tries++) {
    const [, , width, room] = draw(node.type, w, h, size).text!;
    if (
      wrapText(node.text, width, node.type === 'note' ? size + 2 : size).length *
        lineHeight(node.type === 'note' ? size + 2 : size) <=
      room
    ) {
      break;
    }
    // a function's ends widen with its height, so only width makes room in it
    if (node.type === 'function') w += 10;
    else h += 10;
  }

  return w === node.w && h === node.h ? node : { ...node, w, h };
}

type Point = [number, number];

const STUB = 20;
const normals: Record<DiagramSide, Point> = { top: [0, -1], right: [1, 0], bottom: [0, 1], left: [-1, 0] };
const flat = (side: DiagramSide) => side === 'left' || side === 'right';

/** the middle of one side of a shape */
export function sidePoint(node: DiagramNode, side: DiagramSide): Point {
  const [nx, ny] = normals[side];

  return [node.x + (node.w * (nx + 1)) / 2, node.y + (node.h * (ny + 1)) / 2];
}

/** the side of a shape that faces a point */
function facing(node: DiagramNode, [x, y]: Point): DiagramSide {
  const dx = x - (node.x + node.w / 2);
  const dy = y - (node.y + node.h / 2);
  if (Math.abs(dx) / node.w > Math.abs(dy) / node.h) return dx > 0 ? 'right' : 'left';

  return dy > 0 ? 'bottom' : 'top';
}

type Route = Pick<DiagramEdge, 'route' | 'fromSide' | 'toSide' | 'points' | 'keys'>;

// how far the bracket around the rows of a key of several columns stands from its table
const BRACKET = 7;

/** the rows of each table a foreign key connector meets, empty for an end that meets the side as any connector does */
function meets(edge: Route, from: DiagramNode, to: DiagramNode) {
  if (!edge.keys?.length || from.type !== 'table' || to.type !== 'table') return undefined;
  const rows = keyRows(edge.keys, from.text, to.text);
  const at = (node: DiagramNode, side: DiagramSide | undefined, found: number[]) => {
    // one held to the top or bottom has no row to meet there
    const boxes = side === 'top' || side === 'bottom' ? [] : rowBoxes(node, found);
    return boxes.length === found.length ? boxes : [];
  };
  const ends = { from: at(from, edge.fromSide, rows.from), to: at(to, edge.toSide, rows.to), row: rows.to[0] ?? 0 };

  return ends.from.length || ends.to.length ? ends : undefined;
}

/** the sides tables joined by rows leave and arrive by: those facing each other, or the same one when they overlap */
function rowSides(from: DiagramNode, to: DiagramNode): [DiagramSide, DiagramSide] {
  if (to.x >= from.x + from.w + STUB * 2) return ['right', 'left'];
  if (from.x >= to.x + to.w + STUB * 2) return ['left', 'right'];

  return to.x + to.w / 2 < from.x + from.w / 2 ? ['left', 'left'] : ['right', 'right'];
}

/** the sides a connector leaves and arrives by */
export function edgeSides(edge: Route, from: DiagramNode, to: DiagramNode): [DiagramSide, DiagramSide] {
  const bends = edge.points ?? [];
  const rows = meets(edge, from, to);
  if (rows) {
    const sideways = (node: DiagramNode, x: number) => (x < node.x + node.w / 2 ? 'left' : 'right');
    const [out, into] = bends.length
      ? [sideways(from, bends[0].x), sideways(to, bends[bends.length - 1].x)]
      : rowSides(from, to);
    return [edge.fromSide ?? out, edge.toSide ?? into];
  }
  if (bends.length) {
    const first = bends[0];
    const last = bends[bends.length - 1];
    return [edge.fromSide ?? facing(from, [first.x, first.y]), edge.toSide ?? facing(to, [last.x, last.y])];
  }
  const dx = to.x + to.w / 2 - (from.x + from.w / 2);
  const dy = to.y + to.h / 2 - (from.y + from.h / 2);
  const across = Math.abs(dx) / (from.w + to.w) > Math.abs(dy) / (from.h + to.h);

  return [
    edge.fromSide ?? (across ? (dx > 0 ? 'right' : 'left') : dy > 0 ? 'bottom' : 'top'),
    edge.toSide ?? (across ? (dx > 0 ? 'left' : 'right') : dy > 0 ? 'top' : 'bottom'),
  ];
}

/** the right-angled way from one side to another */
function elbow(start: Point, out: DiagramSide, end: Point, into: DiagramSide, shift = 0): Point[] {
  const [ox, oy] = normals[out];
  const [ix, iy] = normals[into];
  const s: Point = [start[0] + ox * STUB, start[1] + oy * STUB];
  const e: Point = [end[0] + ix * STUB, end[1] + iy * STUB];

  if (flat(out) && flat(into)) {
    if (out === into) {
      const x = out === 'right' ? Math.max(s[0], e[0]) + Math.abs(shift) : Math.min(s[0], e[0]) - Math.abs(shift);
      return [start, [x, start[1]], [x, end[1]], end];
    }
    if ((end[0] - start[0]) * ox >= 0) {
      const room = Math.max(0, Math.abs(end[0] - start[0]) / 2 - STUB / 2);
      const x = (start[0] + end[0]) / 2 + Math.max(-room, Math.min(room, shift));
      return [start, [x, start[1]], [x, end[1]], end];
    }
    const y = (start[1] + end[1]) / 2;
    return [start, s, [s[0], y], [e[0], y], e, end];
  }
  if (!flat(out) && !flat(into)) {
    if (out === into) {
      const y = out === 'bottom' ? Math.max(s[1], e[1]) : Math.min(s[1], e[1]);
      return [start, [start[0], y], [end[0], y], end];
    }
    if ((end[1] - start[1]) * oy >= 0) {
      const y = (start[1] + end[1]) / 2;
      return [start, [start[0], y], [end[0], y], end];
    }
    const x = (start[0] + end[0]) / 2;
    return [start, s, [x, s[1]], [x, e[1]], e, end];
  }
  // one corner does it where it lies ahead of both ends
  const corner: Point = flat(out) ? [end[0], start[1]] : [start[0], end[1]];
  const ahead = (corner[0] - start[0]) * ox + (corner[1] - start[1]) * oy >= 0;
  const arriving = (corner[0] - end[0]) * ix + (corner[1] - end[1]) * iy >= 0;
  if (ahead && arriving) return [start, corner, end];
  const turn: Point = flat(out) ? [s[0], e[1]] : [e[0], s[1]];

  return [start, s, turn, e, end];
}

/** the points a connector runs through, from one shape, through its bends, to the other */
export function edgePoints(edge: Route, from: DiagramNode, to: DiagramNode): Point[] {
  const [out, into] = edgeSides(edge, from, to);
  const rows = meets(edge, from, to);
  const meet = (node: DiagramNode, side: DiagramSide, boxes: { y: number; h: number }[]): Point => {
    if (!boxes.length) return sidePoint(node, side);
    const [first, last] = [boxes[0], boxes[boxes.length - 1]];
    const stand = boxes.length > 1 ? BRACKET : 0;
    return [side === 'left' ? node.x - stand : node.x + node.w + stand, (first.y + last.y + last.h) / 2];
  };
  const start = meet(from, out, rows?.from ?? []);
  const end = meet(to, into, rows?.to ?? []);
  // the keys of one table turn at different places, so that their lines can be told apart
  const shift = rows ? ((rows.row % 5) - 2) * 7 : 0;
  const bends: Point[] = (edge.points ?? []).map(p => [p.x, p.y]);
  if (edge.route !== 'elbow') return [start, ...bends, end];
  if (!bends.length) return elbow(start, out, end, into, shift);

  const through = [start, ...bends, end];
  const path: Point[] = [start];
  for (let i = 1; i < through.length; i++) {
    const [a, b] = [through[i - 1], through[i]];
    if (a[0] !== b[0] && a[1] !== b[1]) {
      // leaves the first shape, and arrives at the last, straight out from its side
      const acrossFirst = i === 1 ? flat(out) : i === through.length - 1 ? !flat(into) : true;
      path.push(acrossFirst ? [b[0], a[1]] : [a[0], b[1]]);
    }
    path.push(b);
  }

  return path;
}

/** where a connector's bends can be taken hold of: each bend, and between each pair to make a new one */
export function bendHandles(edge: DiagramEdge, from: DiagramNode, to: DiagramNode) {
  const points = edgePoints(edge, from, to);
  const bends: DiagramPoint[] = edge.points ?? [];
  if (!bends.length) {
    const [x, y] = halfway(points);
    return [{ x, y, index: 0, exists: false }];
  }
  const through: Point[] = [points[0], ...bends.map(p => [p.x, p.y] as Point), points[points.length - 1]];

  return [
    ...bends.map((p, index) => ({ x: p.x, y: p.y, index, exists: true })),
    ...through.slice(1).map((p, index) => ({
      x: (p[0] + through[index][0]) / 2,
      y: (p[1] + through[index][1]) / 2,
      index,
      exists: false,
    })),
  ];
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

export const edgeHeads = (edge: DiagramEdge): [DiagramHead, DiagramHead] => [
  edge.startHead ?? (edge.arrows === 'both' ? 'arrow' : 'none'),
  edge.endHead ?? (edge.arrows === 'none' ? 'none' : 'arrow'),
];

// heads are drawn as shapes of their own, which every program that opens the file shows
function head(kind: DiagramHead, tip: Point, from: Point, color: string, paper: string) {
  if (kind === 'none') return '';
  const angle = Math.atan2(tip[1] - from[1], tip[0] - from[0]);
  const [ux, uy] = [Math.cos(angle), Math.sin(angle)];
  // a point so far back from the tip, and so far to the side of the line
  const at = (back: number, side = 0) =>
    `${num(tip[0] - ux * back - uy * side)} ${num(tip[1] - uy * back + ux * side)}`;
  const solid = (d: string, fill: string) => `<path d="${d}" fill="${fill}" stroke="${color}" stroke-width="1.5"/>`;
  const open = (d: string) => solid(d, 'none');
  const ring = (back: number) => {
    const [cx, cy] = [tip[0] - ux * back, tip[1] - uy * back];
    return `<circle cx="${num(cx)}" cy="${num(cy)}" r="4.5" fill="${paper}" stroke="${color}" stroke-width="1.5"/>`;
  };
  const bar = (back: number) => open(`M${at(back, 7)}L${at(back, -7)}`);
  const foot = open(`M${at(0, 7)}L${at(13)}L${at(0, -7)}`);
  const rhombus = `M${at(0)}L${at(9, 6)}L${at(18)}L${at(9, -6)}Z`;

  switch (kind) {
    case 'arrow':
      return `<path d="M${at(0)}L${at(10, 4.5)}L${at(10, -4.5)}Z" fill="${color}"/>`;
    case 'open':
      return open(`M${at(10, 6)}L${at(0)}L${at(10, -6)}`);
    case 'triangle':
      return solid(`M${at(0)}L${at(13, 7)}L${at(13, -7)}Z`, paper);
    case 'diamond':
      return solid(rhombus, paper);
    case 'diamondFilled':
      return solid(rhombus, color);
    case 'one':
      return bar(8) + bar(13);
    case 'many':
      return foot;
    case 'oneOrMany':
      return foot + bar(17);
    case 'zeroOrOne':
      return bar(8) + ring(18);
    case 'zeroOrMany':
      return foot + ring(19);
  }
}

export const pointsPath = (points: Point[]) =>
  points.map((p, i) => `${i ? 'L' : 'M'}${num(p[0])} ${num(p[1])}`).join('');

export function edgeMarkup(
  edge: DiagramEdge,
  from: DiagramNode,
  to: DiagramNode,
  theme: DiagramTheme,
  paper = canvasColors[theme][''],
): string {
  const color = lineColor(edge.color, theme);
  const points = edgePoints(edge, from, to);
  // an elbow's last leg can have no length, so the heads follow the last that does
  const legs = points.filter((p, i) => !i || p[0] !== points[i - 1][0] || p[1] !== points[i - 1][1]);
  let markup =
    `<path d="${pointsPath(points)}" fill="none" stroke="${color}" stroke-width="1.75" stroke-linejoin="round"` +
    `${edge.dashed ? ' stroke-dasharray="7 5"' : ''}/>`;
  const rows = meets(edge, from, to);
  const sidesAt = edgeSides(edge, from, to);
  [
    { node: from, side: sidesAt[0], boxes: rows?.from ?? [] },
    { node: to, side: sidesAt[1], boxes: rows?.to ?? [] },
  ].forEach(({ node, side, boxes }) => {
    if (boxes.length < 2) return;
    const x = side === 'left' ? node.x : node.x + node.w;
    const out = x + (side === 'left' ? -BRACKET : BRACKET);
    const last = boxes[boxes.length - 1];
    markup +=
      `<path d="M${num(x)} ${num(boxes[0].y + 3)}H${num(out)}V${num(last.y + last.h - 3)}H${num(x)}" ` +
      `fill="none" stroke="${color}" stroke-width="1.5"/>`;
  });
  if (legs.length > 1) {
    const [start, end] = edgeHeads(edge);
    markup += head(end, legs[legs.length - 1], legs[legs.length - 2], color, paper);
    markup += head(start, legs[0], legs[1], color, paper);
  }

  return markup;
}

/** where a connector's label goes: above its longest level stretch, or else over the middle of its longest */
export function labelPlace(edge: DiagramEdge, from: DiagramNode, to: DiagramNode) {
  // points along a straight run are one stretch, not several
  const points = edgePoints(edge, from, to).filter((p, i, all) => {
    if (!i || i === all.length - 1) return true;
    const [a, b] = [all[i - 1], all[i + 1]];
    return !((a[0] === p[0] && p[0] === b[0]) || (a[1] === p[1] && p[1] === b[1]));
  });
  const legs = points.slice(1).map((p, i) => ({
    x: (p[0] + points[i][0]) / 2,
    y: (p[1] + points[i][1]) / 2,
    length: Math.hypot(p[0] - points[i][0], p[1] - points[i][1]),
    level: Math.abs(p[1] - points[i][1]) < 1,
  }));
  // a level stretch is preferred, as words sit along it
  const score = (leg: (typeof legs)[number]) => leg.length * (leg.level ? 1.6 : 1);

  return legs.reduce((best, leg) => (score(leg) > score(best) ? leg : best), legs[0]);
}

/** a connector's label, drawn over every shape so that a short connector's can still be read */
export function edgeLabelMarkup(
  edge: DiagramEdge,
  from: DiagramNode,
  to: DiagramNode,
  theme: DiagramTheme,
  paper = canvasColors[theme][''],
): string {
  if (!edge.text && !edge.tech) {
    return '';
  }
  const place = labelPlace(edge, from, to);
  const size = edge.fontSize || FONT_SIZE - 1;
  // in the line's color unless another is chosen, so a colored path reads as one thing
  const color = inkColor(edge.textColor ?? edge.color, theme);
  const wrap = (text: string) => wrapText(text, (360 * size) / FONT_SIZE, size);
  const lines = [...(edge.text ? wrap(edge.text) : []), ...(edge.tech ? wrap(`[${edge.tech}]`) : [])];
  const width = Math.max(...lines.map(row => row.length)) * size * 0.61 + 8;
  const height = lines.length * lineHeight(size);
  const x = place.x;
  const y = place.level ? place.y - height / 2 - 3 : place.y;
  const top = y - ((lines.length - 1) * lineHeight(size)) / 2;

  return (
    `<rect x="${num(x - width / 2)}" y="${num(y - height / 2)}" width="${num(width)}" height="${num(height)}" ` +
    `rx="3" fill="${paper}"/>` +
    lines.map((row, i) => line(row, x, top + i * lineHeight(size), { size, color, font: MONO }, 'middle')).join('')
  );
}

/** groups lie under the connectors, everything else over them */
export function layers(data: DiagramData) {
  return {
    groups: data.nodes.filter(node => isContainer(node.type)),
    shapes: data.nodes.filter(node => !isContainer(node.type)),
  };
}

/** the box around everything drawn */
export function bounds(data: DiagramData) {
  if (!data.nodes.length) {
    return { x: 0, y: 0, w: 320, h: 200 };
  }
  const bends = data.edges.flatMap(edge => edge.points ?? []);
  const xs = [...data.nodes.flatMap(node => [node.x - loopReach(node), node.x + node.w]), ...bends.map(p => p.x)];
  const ys = [...data.nodes.flatMap(node => [node.y, node.y + node.h]), ...bends.map(p => p.y)];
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
  const paper = paperColor(data, theme);
  const connectors = (markup: typeof edgeMarkup) =>
    data.edges
      .map(edge => {
        const from = byId.get(edge.from);
        const to = byId.get(edge.to);
        return from && to ? markup(edge, from, to, theme, paper) : '';
      })
      .join('');
  const fill = transparent ? '' : `<rect x="${x}" y="${y}" width="${width}" height="${height}" fill="${paper}"/>`;
  const svg =
    `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="${x} ${y} ${width} ${height}">` +
    fill +
    groups.map(node => nodeMarkup(node, theme, '', paper)).join('') +
    connectors(edgeMarkup) +
    shapes.map(node => nodeMarkup(node, theme, '', paper)).join('') +
    connectors(edgeLabelMarkup) +
    '</svg>';

  return { svg, width, height };
}
