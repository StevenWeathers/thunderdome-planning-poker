import { describe, expect, it } from 'vitest';

import { cooldownDates, startAfterCooldown } from './cooldown';
import type { Sprint } from '../../types/sprint';

const sprint = (id: string, values: Partial<Sprint>) => ({ id, teamId: null, ...values }) as Sprint;
const started = (id: string, endDate: string, values: Partial<Sprint> = {}) =>
  sprint(id, { endDate, startedAt: '2026-01-01T00:00:00Z', ...values });

describe('cooldown', () => {
  it('runs for whole weeks from the day after the sprint ends', () => {
    expect(cooldownDates('2026-03-13', 2)).toEqual({ start: '2026-03-14', end: '2026-03-27' });
  });

  it("suggests the start after the cooldown of the team's last planned end", () => {
    const sprints = [
      started('a', '2026-02-13'),
      started('b', '2026-03-13', { completedAt: '2026-03-01T00:00:00Z' }),
      started('c', '2026-05-01', { teamId: 't1' }),
      sprint('d', { endDate: '2026-09-01', startedAt: null }),
    ];

    expect(startAfterCooldown(sprints, sprint('next', {}), 2, '2026-03-02')).toBe('2026-03-28');
  });

  it('suggests today once the cooldown is over, and nothing when there is no sprint before', () => {
    expect(startAfterCooldown([started('a', '2026-02-13')], sprint('next', {}), 2, '2026-06-01')).toBe('2026-06-01');
    expect(startAfterCooldown([], sprint('next', {}), 2, '2026-06-01')).toBeUndefined();
  });
});
