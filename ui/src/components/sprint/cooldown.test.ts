import { describe, expect, it } from 'vitest';

import { cooldownDates, startAfterCooldown, openCooldowns, runningCooldowns, nextStart } from './cooldown';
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

describe('openCooldowns', () => {
  const sprints = [
    { id: 'over', state: 'completed', endDate: '2027-01-01', cooldownEndDate: '2027-01-15' },
    { id: 'running', state: 'completed', endDate: '2027-02-01', cooldownEndDate: '2027-02-15' },
    { id: 'planned', state: 'planned', endDate: '2027-03-01', cooldownEndDate: '2027-03-15' },
    { id: 'undated', state: 'planned', endDate: '', cooldownEndDate: '' },
  ] as any[];
  const ids = (found: { id: string }[]) => found.map(sprint => sprint.id);

  it('offers those not over, and the one an item is already in', () => {
    expect(ids(openCooldowns(sprints, true, null, '2027-02-10'))).toEqual(['running', 'planned']);
    expect(ids(openCooldowns(sprints, true, 'over', '2027-02-10'))).toEqual(['over', 'running', 'planned']);
    expect(ids(openCooldowns(sprints, false, 'over', '2027-02-10'))).toEqual([]);
  });

  it('counts as running once the sprint is over', () => {
    expect(ids(runningCooldowns(sprints, true, '2027-02-10'))).toEqual(['running']);
  });
});

describe('nextStart', () => {
  const ending = (endDate: string, teamId = '') => ({ endDate, teamId }) as any;

  it('follows the last sprint of the team, planned ones included', () => {
    const sprints = [ending('2027-03-15'), ending('2027-03-29'), ending('2027-06-01', 't1')];

    expect(nextStart(sprints, '', 0, '2027-03-01')).toBe('2027-03-30');
  });

  it('leaves room for the cooldown', () => {
    expect(nextStart([ending('2027-03-15')], '', 2, '2027-03-01')).toBe('2027-03-30');
  });

  it('is never before today, which it is with none to follow', () => {
    expect(nextStart([ending('2027-01-15')], '', 0, '2027-03-01')).toBe('2027-03-01');
    expect(nextStart([ending('')], '', 2, '2027-03-01')).toBe('2027-03-01');
  });
});
