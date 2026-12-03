import { layoutTimeline } from '../timeline/timelineLayout';

import type { TimelineRow } from '../timeline/Timeline.svelte';

// the colors of the bars, by the tailwind class a row names
const barColors: Record<string, string> = {
  'bg-gray-400': '#9ca3af',
  'bg-blue-500': '#3b82f6',
  'bg-green-500': '#22c55e',
  'bg-violet-500': '#8b5cf6',
};

const nameWidth = 240;
const imageWidth = 1600;
const rowHeight = 28;
const headHeight = 56;
const groupHeight = 26;
const scale = 2;
const font = '13px system-ui, sans-serif';

export type RoadmapImageOptions = {
  title: string;
  /** YYYY-MM-DD */
  today: string;
  locale: string;
  /** says how many rows have no dates, so are left out */
  undatedNote?: (count: number) => string;
};

/** the text cut short with an ellipsis to fit the width */
function fit(context: CanvasRenderingContext2D, text: string, width: number): string {
  if (context.measureText(text).width <= width) {
    return text;
  }
  let cut = text;
  while (cut.length > 1 && context.measureText(`${cut}…`).width > width) {
    cut = cut.slice(0, -1);
  }

  return `${cut}…`;
}

/**
 * draws the dated rows as a timeline on a canvas: the months, the groups and rows with their bars, how far the work
 * under them is done, and today. Null when no row has a date.
 */
export function drawRoadmapImage(rows: TimelineRow[], options: RoadmapImageOptions): HTMLCanvasElement | null {
  const layout = layoutTimeline(rows, options.today, options.locale);
  if (layout.bars.length === 0) {
    return null;
  }

  const pixels = Math.min(12, (imageWidth - nameWidth) / layout.days);
  const groups = layout.bars.reduce((count, bar, at) => {
    const group = bar.entry.group ?? '';

    return count + (group !== '' && group !== (layout.bars[at - 1]?.entry.group ?? '') ? 1 : 0);
  }, 0);
  const note = layout.undated.length > 0 && options.undatedNote ? options.undatedNote(layout.undated.length) : '';
  const width = Math.ceil(nameWidth + layout.days * pixels);
  const height = headHeight + layout.bars.length * rowHeight + groups * groupHeight + (note ? 30 : 10);

  const canvas = document.createElement('canvas');
  canvas.width = width * scale;
  canvas.height = height * scale;
  const context = canvas.getContext('2d');
  if (!context) {
    return null;
  }
  context.scale(scale, scale);
  context.fillStyle = '#ffffff';
  context.fillRect(0, 0, width, height);
  context.textBaseline = 'middle';

  context.font = `bold 15px system-ui, sans-serif`;
  context.fillStyle = '#111827';
  context.fillText(fit(context, options.title, width - 16), 8, 14);

  // the months
  context.font = font;
  for (const month of layout.months) {
    const left = nameWidth + month.offset * pixels;
    context.strokeStyle = '#e5e7eb';
    context.beginPath();
    context.moveTo(left, 30);
    context.lineTo(left, height);
    context.stroke();
    context.fillStyle = '#4b5563';
    context.fillText(fit(context, month.label, month.length * pixels - 6), left + 4, 43);
  }

  let y = headHeight;
  let previous = '';
  layout.bars.forEach(bar => {
    const group = bar.entry.group ?? '';
    if (group !== '' && group !== previous) {
      context.fillStyle = '#f3f4f6';
      context.fillRect(0, y, width, groupHeight);
      context.font = `bold ${font}`;
      context.fillStyle = '#374151';
      context.fillText(fit(context, group, width - 16), 8, y + groupHeight / 2);
      context.font = font;
      y += groupHeight;
    }
    previous = group;

    context.fillStyle = '#1f2937';
    context.fillText(fit(context, bar.entry.label, nameWidth - 16), 8, y + rowHeight / 2);

    const left = nameWidth + bar.offset * pixels;
    const length = Math.max(4, bar.length * pixels);
    const color = barColors[bar.entry.color] ?? barColors['bg-gray-400'];
    context.fillStyle = color;
    context.fillRect(left, y + 6, length, rowHeight - 12);
    if (bar.entry.progress) {
      // the part that is done, darker
      context.fillStyle = 'rgba(0, 0, 0, 0.3)';
      context.fillRect(left, y + 6, length * bar.entry.progress, rowHeight - 12);
    }
    y += rowHeight;
  });

  if (layout.today !== null) {
    const left = nameWidth + (layout.today + 0.5) * pixels;
    context.strokeStyle = '#dc2626';
    context.lineWidth = 1.5;
    context.beginPath();
    context.moveTo(left, 30);
    context.lineTo(left, y);
    context.stroke();
  }

  if (note) {
    context.fillStyle = '#4b5563';
    context.fillText(note, 8, y + 16);
  }

  return canvas;
}
