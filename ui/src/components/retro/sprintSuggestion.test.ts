import { describe, expect, it } from 'vitest';
import { likelySprint, nextSprint } from './sprintSuggestion';

import type { SprintChoice } from '../../types/sprint';

const today = new Date(2030, 5, 20, 12);
const choice = (id: string, more: Partial<SprintChoice> = {}): SprintChoice => ({
  id,
  name: id,
  projectId: 'p',
  projectName: 'Project',
  teamId: 't',
  state: 'planned',
  startDate: '',
  endDate: '',
  ...more,
});
const done = (id: string, day: number, more: Partial<SprintChoice> = {}) =>
  choice(id, { state: 'completed', completedAt: new Date(2030, 5, day, 9).toISOString(), ...more });
const active = (id: string, endDay: number) => choice(id, { state: 'active', endDate: `2030-06-${endDay}` });

describe('likelySprint', () => {
  it('picks the most recently completed sprint', () => {
    expect(likelySprint([done('older', 10), done('newer', 18)], today)).toBe('newer');
  });

  it('picks a sprint about to end over one completed earlier', () => {
    expect(likelySprint([done('old', 10), active('ending', 22)], today)).toBe('ending');
  });

  it('passes over sprints that are planned, far from ending or long done', () => {
    const long = choice('long', { state: 'completed', completedAt: new Date(2030, 3, 1).toISOString() });
    expect(likelySprint([choice('planned'), active('running', 29), long], today)).toBe('');
  });

  it('picks nothing when two ended the same day', () => {
    expect(likelySprint([done('a', 20), active('b', 20)], today)).toBe('');
  });
});

describe('nextSprint', () => {
  const current = done('current', 18);

  it('picks the active sprint of the same project and team', () => {
    const other = choice('other', { state: 'active', teamId: 'u' });
    expect(nextSprint([other, active('now', 29), choice('later'), current], current)).toBe('now');
  });

  it('picks the first planned when none is active', () => {
    expect(nextSprint([current, choice('next'), choice('after')], current)).toBe('next');
  });

  it('passes over sprints that started before the current one', () => {
    const from = { ...current, startDate: '2030-06-10' };
    const earlier = choice('earlier', { startDate: '2030-06-01' });
    expect(nextSprint([earlier, choice('next', { startDate: '2030-06-24' })], from)).toBe('next');
  });

  it('picks nothing without a sprint to follow or one after it', () => {
    expect(nextSprint([choice('next')], undefined)).toBe('');
    expect(nextSprint([current, choice('elsewhere', { projectId: 'q' })], current)).toBe('');
  });
});
