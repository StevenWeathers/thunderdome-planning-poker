import type { Storyboard } from '../../types/storyboard';
import { activitySegments } from './activities';

// the fills of the story colors, which the board gets from Tailwind classes an image can't use
const fills: Record<string, string> = {
  gray: '#e5e7eb',
  red: '#fecaca',
  orange: '#fed7aa',
  yellow: '#fef08a',
  green: '#bbf7d0',
  teal: '#99f6e4',
  blue: '#bfdbfe',
  indigo: '#c7d2fe',
  purple: '#e9d5ff',
  pink: '#fbcfe8',
};

const fillOf = (color: string) => fills[color] ?? fills.gray;

const PADDING = 24;
const COLUMN_WIDTH = 220;
const COLUMN_GAP = 12;
const CARD_PADDING = 8;
const LINE_HEIGHT = 16;
const CHARS_PER_LINE = 28;
const MAX_LINES = 6;
const TITLE_HEIGHT = 48;
const GOAL_HEIGHT = 36;
const COLUMN_HEAD_HEIGHT = 28;
const ACTIVITY_HEIGHT = 28;
const CARD_GAP = 8;
const GOAL_GAP = 24;
// browsers refuse canvases bigger than this on a side, or a few times this in area
const MAX_CANVAS_SIDE = 16384;
const MAX_CANVAS_AREA = 120_000_000;

/** escapes text for XML and HTML */
export function escapeXml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

/** breaks text into lines of about the given length at spaces, cutting a word that is longer than a line */
export function wrapText(text: string, width = CHARS_PER_LINE, maxLines = MAX_LINES): string[] {
  const lines: string[] = [];
  let line = '';
  for (const word of text.trim().split(/\s+/).filter(Boolean)) {
    let rest = word;
    while (rest.length > width) {
      if (line) {
        lines.push(line);
        line = '';
      }
      lines.push(rest.slice(0, width));
      rest = rest.slice(width);
    }
    if (line && line.length + 1 + rest.length > width) {
      lines.push(line);
      line = rest;
    } else {
      line = line ? `${line} ${rest}` : rest;
    }
  }
  if (line) {
    lines.push(line);
  }
  if (lines.length > maxLines) {
    const kept = lines.slice(0, maxLines);
    kept[maxLines - 1] = `${kept[maxLines - 1].slice(0, Math.max(0, width - 1))}…`;

    return kept;
  }

  return lines.length ? lines : [''];
}

export type BoardImage = { svg: string; width: number; height: number };

/** draws the goals, columns and stories of a storyboard as an SVG, so that it can be an image of any size */
export function boardImage(storyboard: Pick<Storyboard, 'name' | 'goals'>): BoardImage {
  const goals = storyboard.goals ?? [];
  let width = PADDING * 2 + COLUMN_WIDTH;
  let y = PADDING;
  const parts: string[] = [];

  parts.push(
    `<text x="${PADDING}" y="${y + 24}" font-size="22" font-weight="700" fill="#111827">${escapeXml(storyboard.name ?? '')}</text>`,
  );
  y += TITLE_HEIGHT;

  for (const goal of goals) {
    const goalWidth = Math.max(1, goal.columns.length) * (COLUMN_WIDTH + COLUMN_GAP) - COLUMN_GAP;
    width = Math.max(width, PADDING * 2 + goalWidth);
    parts.push(
      `<rect x="${PADDING}" y="${y}" width="${goalWidth}" height="${GOAL_HEIGHT}" rx="6" fill="#1f2937"/>`,
      `<text x="${PADDING + 12}" y="${y + 23}" font-size="15" font-weight="700" fill="#ffffff">${escapeXml(goal.name)}</text>`,
    );
    y += GOAL_HEIGHT + CARD_GAP;

    if (goal.activities?.length) {
      let index = 0;
      for (const { activity, columns } of activitySegments(goal)) {
        if (activity) {
          const x = PADDING + index * (COLUMN_WIDTH + COLUMN_GAP);
          const span = columns.length * (COLUMN_WIDTH + COLUMN_GAP) - COLUMN_GAP;
          // about as many characters as the heading is wide
          const [name] = wrapText(activity.name, columns.length * CHARS_PER_LINE, 1);
          parts.push(
            `<rect x="${x}" y="${y}" width="${span}" height="${ACTIVITY_HEIGHT}" rx="4" fill="#e0e7ff"/>`,
            `<text x="${x + 8}" y="${y + 19}" font-size="13" font-weight="700" fill="#312e81">${escapeXml(name)}</text>`,
          );
        }
        index += columns.length;
      }
      y += ACTIVITY_HEIGHT + CARD_GAP;
    }

    let tallest = COLUMN_HEAD_HEIGHT;
    goal.columns.forEach((column, index) => {
      const x = PADDING + index * (COLUMN_WIDTH + COLUMN_GAP);
      let cy = y;
      parts.push(
        `<text x="${x + 4}" y="${cy + 18}" font-size="13" font-weight="700" fill="#374151">${escapeXml(column.name)}</text>`,
      );
      cy += COLUMN_HEAD_HEIGHT;
      for (const story of column.stories) {
        const lines = wrapText(story.name || '');
        const points = story.points ? ` · ${story.points}` : '';
        const height = CARD_PADDING * 2 + lines.length * LINE_HEIGHT + (points || story.closed ? LINE_HEIGHT : 0);
        parts.push(
          `<rect x="${x}" y="${cy}" width="${COLUMN_WIDTH}" height="${height}" rx="6" fill="${fillOf(story.color)}" stroke="#9ca3af"/>`,
        );
        lines.forEach((text, i) => {
          parts.push(
            `<text x="${x + CARD_PADDING}" y="${cy + CARD_PADDING + LINE_HEIGHT * (i + 1) - 4}" font-size="12" fill="#111827">${escapeXml(text)}</text>`,
          );
        });
        if (points || story.closed) {
          parts.push(
            `<text x="${x + CARD_PADDING}" y="${cy + height - CARD_PADDING}" font-size="11" fill="#4b5563">${escapeXml(`${story.closed ? '✓' : ''}${points}`.trim())}</text>`,
          );
        }
        cy += height + CARD_GAP;
      }
      tallest = Math.max(tallest, cy - y);
    });
    y += tallest + GOAL_GAP;
  }

  const height = Math.max(y, PADDING * 2 + TITLE_HEIGHT);
  const svg =
    `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}" ` +
    `font-family="Arial, Helvetica, sans-serif"><rect width="100%" height="100%" fill="#ffffff"/>${parts.join('')}</svg>`;

  return { svg, width, height };
}

/** how much an image of the size can be scaled up for sharpness and still be a canvas the browser makes */
export function canvasScale(width: number, height: number, wanted = 2): number {
  const bySide = MAX_CANVAS_SIDE / Math.max(width, height);
  const byArea = Math.sqrt(MAX_CANVAS_AREA / (width * height));

  return Math.min(wanted, bySide, byArea);
}

/** the SVG of a board as a PNG, or null when the browser can't draw it */
export async function svgToPng({ svg, width, height }: BoardImage): Promise<Blob | null> {
  const scale = canvasScale(width, height);
  if (!(scale > 0)) {
    return null;
  }
  const image = new Image();
  image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
  try {
    await image.decode();
  } catch {
    return null;
  }
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, Math.floor(width * scale));
  canvas.height = Math.max(1, Math.floor(height * scale));
  const context = canvas.getContext('2d');
  if (!context) {
    return null;
  }
  context.scale(scale, scale);
  context.drawImage(image, 0, 0, width, height);

  return new Promise(resolve => canvas.toBlob(blob => resolve(blob), 'image/png'));
}

/** a printable page of a storyboard: each goal starts a block, and a story or a column heading is never split between pages */
export function boardPrintHtml(
  storyboard: Pick<Storyboard, 'name' | 'goals'>,
  doneLabel: string,
  direction: 'ltr' | 'rtl' = 'ltr',
): string {
  const goals = (storyboard.goals ?? [])
    .map(goal => {
      const section = (column: (typeof goal.columns)[number]) => {
        const stories = column.stories
          .map(story => {
            const meta = [story.closed ? doneLabel : '', story.points].filter(Boolean).join(' · ');

            return (
              `<li style="background:${fillOf(story.color)}"><span>${escapeXml(story.name || '')}</span>` +
              (meta ? `<small>${escapeXml(meta)}</small>` : '') +
              '</li>'
            );
          })
          .join('');

        return `<section class="column"><h3>${escapeXml(column.name)}</h3><ul>${stories}</ul></section>`;
      };
      const columns = activitySegments(goal)
        .map(segment => {
          const sections = segment.columns.map(section).join('');

          return segment.activity
            ? `<div class="activity"><h4>${escapeXml(segment.activity.name)}</h4><div class="columns">${sections}</div></div>`
            : sections;
        })
        .join('');

      return `<section class="goal"><h2>${escapeXml(goal.name)}</h2><div class="columns">${columns}</div></section>`;
    })
    .join('');

  return (
    `<!doctype html><html dir="${direction}"><head><meta charset="utf-8"><title>${escapeXml(storyboard.name ?? '')}</title><style>` +
    '@page{size:landscape;margin:12mm}' +
    'body{font-family:Arial,Helvetica,sans-serif;color:#111827;margin:0}' +
    'h1{font-size:20px;margin:0 0 12px}' +
    'h2{font-size:15px;background:#1f2937;color:#fff;padding:6px 10px;border-radius:4px;margin:0 0 8px}' +
    'h3{font-size:13px;margin:0 0 6px}' +
    'h4{font-size:13px;margin:0 0 6px;padding:4px 8px;background:#e0e7ff;color:#312e81;border-radius:4px;' +
    '-webkit-print-color-adjust:exact;print-color-adjust:exact;break-after:avoid}' +
    '.goal{margin-bottom:16px}' +
    '.columns{display:flex;flex-wrap:wrap;gap:12px;align-items:flex-start}' +
    '.column{width:200px;break-inside:avoid-column}' +
    'ul{list-style:none;margin:0;padding:0}' +
    'li{border:1px solid #9ca3af;border-radius:4px;padding:6px 8px;margin-bottom:6px;font-size:12px;break-inside:avoid;' +
    '-webkit-print-color-adjust:exact;print-color-adjust:exact}' +
    'li small{display:block;color:#4b5563;margin-top:2px}' +
    `</style></head><body><h1>${escapeXml(storyboard.name ?? '')}</h1>${goals}</body></html>`
  );
}
