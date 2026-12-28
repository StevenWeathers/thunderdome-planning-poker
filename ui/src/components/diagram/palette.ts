// the colors of diagrams, which sketchboards share
import type { DiagramColor, HexColor, NamedColor } from '../../types/diagram';

export const palette: Record<'light' | 'dark', Record<NamedColor, { fill: string; stroke: string }>> = {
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

export const namedColors = Object.keys(palette.light) as NamedColor[];

// custom colors are written into SVG, so nothing but six hex digits is one
export const isHex = (value: unknown): value is HexColor =>
  typeof value === 'string' && /^#[0-9a-fA-F]{6}$/.test(value);

export const isColor = (value: unknown): value is DiagramColor =>
  isHex(value) || (namedColors as unknown[]).includes(value);

/** what was typed as a color, with or without its #, or nothing when it isn't one */
export function parseHex(text: string): HexColor | undefined {
  const value = `#${text.trim().replace(/^#/, '').toLowerCase()}`;

  return isHex(value) ? value : undefined;
}

/** the fill and the stronger shade of a color. A custom one is the same for both, whatever the theme. */
export function shades(color: DiagramColor | undefined, theme: 'light' | 'dark') {
  if (isHex(color)) return { fill: color as string, stroke: color as string };

  return palette[theme][color ?? 'default'] ?? palette[theme].default;
}

const channels = (color: HexColor) => [1, 3, 5].map(at => parseInt(color.slice(at, at + 2), 16));

// relative luminance as WCAG defines it
function luminance(color: HexColor) {
  const [r, g, b] = channels(color).map(c => {
    const share = c / 255;
    return share <= 0.04045 ? share / 12.92 : ((share + 0.055) / 1.055) ** 2.4;
  });

  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** black or white, whichever stands out more on the color */
export function readableOn(color: HexColor): '#000000' | '#ffffff' {
  const light = luminance(color);

  return (light + 0.05) / 0.05 >= 1.05 / (light + 0.05) ? '#000000' : '#ffffff';
}

/** the border of a custom fill: darker, or lighter where it is too dark for that to show */
export function borderOf(color: HexColor): string {
  const toward = luminance(color) < 0.05 ? 255 : 0;

  return `#${channels(color)
    .map(c =>
      Math.round(c + (toward - c) * 0.35)
        .toString(16)
        .padStart(2, '0'),
    )
    .join('')}`;
}

// enough to choose from without crowding the panel
const USED = 10;

/** the custom colors among those of what is drawn, each once, in the order met */
export function usedColors(colors: Iterable<DiagramColor | undefined>): HexColor[] {
  const used = new Set<HexColor>();
  for (const color of colors) {
    if (isHex(color)) used.add(color.toLowerCase() as HexColor);
  }

  return [...used].slice(0, USED);
}
