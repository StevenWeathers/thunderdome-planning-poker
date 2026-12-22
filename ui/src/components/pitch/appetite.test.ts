import { describe, expect, it } from 'vitest';

import { timeLeft } from './appetite';

const started = '2027-03-01T12:00:00Z';

describe('timeLeft', () => {
  it('has nothing to count before work starts', () => {
    expect(timeLeft(null, 2, '2027-04-09', '2027-03-01')).toBeNull();
  });

  it('counts the weeks from the day work started, that day included', () => {
    expect(timeLeft(started, 2, '2027-04-09', '2027-03-04')).toEqual({ due: '2027-03-14', daysLeft: 10 });
  });

  it('is due no later than the sprint ends', () => {
    expect(timeLeft(started, 6, '2027-03-12', '2027-03-04')).toEqual({ due: '2027-03-12', daysLeft: 8 });
  });

  it('goes negative once past due, with or without a sprint end', () => {
    expect(timeLeft(started, 2, '', '2027-03-17')).toEqual({ due: '2027-03-14', daysLeft: -3 });
  });
});
