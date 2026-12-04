import { describe, expect, it } from 'vitest';
import { drawRoadmapImage } from './roadmapImage';

import type { TimelineRow } from '../timeline/Timeline.svelte';

const row = (id: string, start: string, end: string, extra: Partial<TimelineRow> = {}): TimelineRow => ({
  id,
  start,
  end,
  label: `Work ${id}`,
  href: '',
  color: 'bg-blue-500',
  title: '',
  ...extra,
});

const options = { title: '2027', today: '2027-02-01', locale: 'en' };

describe('drawRoadmapImage', () => {
  it('has nothing to draw without dates', () => {
    expect(drawRoadmapImage([], options)).toBeNull();
    expect(drawRoadmapImage([row('a', '', '')], options)).toBeNull();
  });

  it('draws a row for each dated one, and a heading for each group', () => {
    const plain = drawRoadmapImage(
      [row('a', '2027-01-01', '2027-02-01'), row('b', '2027-03-01', '2027-04-01')],
      options,
    )!;
    const grouped = drawRoadmapImage(
      [row('a', '2027-01-01', '2027-02-01', { group: 'Now' }), row('b', '2027-03-01', '2027-04-01', { group: 'Next' })],
      options,
    )!;

    expect(plain.width).toBeGreaterThan(0);
    expect(plain.height).toBeGreaterThan(0);
    // two headings of 26 pixels, drawn twice as large for a sharp image
    expect(grouped.height - plain.height).toBe(2 * 26 * 2);
  });

  it('notes the rows left out for having no dates, and gives a png', async () => {
    const without = drawRoadmapImage([row('a', '2027-01-01', '2027-02-01')], options)!;
    const noted = drawRoadmapImage([row('a', '2027-01-01', '2027-02-01'), row('b', '', '')], {
      ...options,
      undatedNote: count => `${count} without dates`,
    })!;

    expect(noted.height).toBeGreaterThan(without.height);
    const blob = await new Promise<Blob | null>(resolve => noted.toBlob(resolve, 'image/png'));
    expect(blob?.type).toBe('image/png');
    expect(blob!.size).toBeGreaterThan(100);
  });
});
