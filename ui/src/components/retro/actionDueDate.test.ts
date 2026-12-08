import { describe, expect, it } from 'vitest';
import { formatDueDate, isOverdue, today } from './actionDueDate';

describe('actionDueDate', () => {
  const now = new Date(2027, 2, 15, 23, 30);

  it('writes today by the local calendar day', () => {
    expect(today(now)).toBe('2027-03-15');
    expect(today(new Date(2027, 0, 5))).toBe('2027-01-05');
  });

  it.each([
    ['yesterday is overdue', '2027-03-14', false, true],
    ['today is not overdue yet', '2027-03-15', false, false],
    ['tomorrow is not overdue', '2027-03-16', false, false],
    ['a finished action is never overdue', '2027-03-01', true, false],
    ['no date is never overdue', '', false, false],
    ['a missing date is never overdue', undefined, false, false],
  ])('%s', (_name, dueDate, completed, expected) => {
    expect(isOverdue(dueDate as string | undefined, completed as boolean, now)).toBe(expected);
  });

  it('formats the day as written, whatever the time zone', () => {
    expect(formatDueDate('2027-03-01', 'en-US')).toBe('Mar 1, 2027');
    expect(formatDueDate('2027-12-31', 'en-US')).toBe('Dec 31, 2027');
  });

  it('shows what it cannot read as it is', () => {
    expect(formatDueDate('soon')).toBe('soon');
  });
});
