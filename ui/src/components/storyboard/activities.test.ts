import { describe, expect, it } from 'vitest';

import { activityPlaceBefore, activitySegments, columnActivity } from './activities';

const column = (id: string, activity_id: string | null = null) => ({ id, activity_id }) as any;
const goal = {
  activities: [{ id: 'buy', name: 'Buy' }],
  columns: [column('a'), column('b', 'buy'), column('c', 'buy'), column('d')],
};

describe('activitySegments', () => {
  it('heads neighbouring columns of an activity together', () => {
    expect(activitySegments(goal).map(s => [s.activity?.name ?? '', s.columns.map(c => c.id).join('')])).toEqual([
      ['', 'a'],
      ['Buy', 'bc'],
      ['', 'd'],
    ]);
  });

  it('keeps keys apart while a drag has an activity split', () => {
    const split = { ...goal, columns: [column('b', 'buy'), column('a'), column('c', 'buy')] };

    expect(activitySegments(split).map(s => s.key)).toEqual(['b', 'a', 'c']);
  });
});

describe('activityPlaceBefore', () => {
  const segments = activitySegments(goal);

  it('goes in front of what is before, or what follows the next', () => {
    expect(activityPlaceBefore(segments, 1, -1)).toBe('a');
    expect(activityPlaceBefore(segments, 1, 1)).toBe('');
    expect(activityPlaceBefore(segments, 0, 1)).toBe('d');
  });

  it('stops at the ends', () => {
    expect(activityPlaceBefore(segments, 0, -1)).toBeNull();
    expect(activityPlaceBefore(segments, 2, 1)).toBeNull();
  });
});

describe('columnActivity', () => {
  it('is the activity of the goal the column is in', () => {
    expect(columnActivity(goal, column('b', 'buy'))?.name).toBe('Buy');
    expect(columnActivity(goal, column('a'))).toBeUndefined();
    expect(columnActivity(undefined, column('b', 'buy'))).toBeUndefined();
  });
});
