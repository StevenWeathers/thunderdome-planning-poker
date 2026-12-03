import { describe, expect, it } from 'vitest';
import { formatDuration, fromLocalInput, maxWorklogMinutes, parseDuration, toLocalInput } from './worklogTime';

describe('parseDuration', () => {
  it.each([
    ['1h 30m', 90],
    ['1h30m', 90],
    ['1h 30', 90],
    ['  2H ', 120],
    ['45m', 45],
    ['45 min', 45],
    ['2 hours', 120],
    ['1.5h', 90],
    ['0,25h', 15],
    ['1:30', 90],
    ['0:05', 5],
    ['1000h', 60000],
  ])('reads %s as %i minutes', (text, minutes) => {
    expect(parseDuration(text)).toBe(minutes);
  });

  it.each([
    [''],
    ['   '],
    ['90'],
    ['soon'],
    ['0m'],
    ['0h'],
    ['1:75'],
    ['-5m'],
    ['1h 30m 10s'],
    ['1001h'],
    [`${maxWorklogMinutes + 1}m`],
  ])('does not read "%s"', text => {
    expect(parseDuration(text)).toBeNull();
  });
});

describe('parseDuration for time remaining', () => {
  it.each([
    ['0', 0],
    ['0m', 0],
    ['0h', 0],
    ['0:00', 0],
    [' 0 ', 0],
    ['1h 30m', 90],
    ['45m', 45],
  ])('reads %s as %i minutes', (text, minutes) => {
    expect(parseDuration(text, { allowZero: true })).toBe(minutes);
  });

  it.each([[''], ['00'], ['soon'], ['-1m'], ['1001h']])('does not read "%s"', text => {
    expect(parseDuration(text, { allowZero: true })).toBeNull();
  });

  it('still takes no time spent of nothing', () => {
    expect(parseDuration('0')).toBeNull();
    expect(parseDuration('0m')).toBeNull();
  });
});

describe('formatDuration', () => {
  it.each([
    [5, '5m'],
    [60, '1h'],
    [90, '1h 30m'],
    [125, '2h 5m'],
    [0, '0m'],
  ])('writes %i minutes as %s', (minutes, text) => {
    expect(formatDuration(minutes)).toBe(text);
  });
});

describe('local date and time', () => {
  it('writes a moment as the local time of an input, and reads it back', () => {
    const moment = new Date(2026, 11, 2, 9, 5, 30);

    expect(toLocalInput(moment)).toBe('2026-12-02T09:05');
    expect(fromLocalInput('2026-12-02T09:05')?.getTime()).toBe(new Date(2026, 11, 2, 9, 5).getTime());
  });

  it.each([[''], ['2026-12-02'], ['soon'], ['2026-13-45T10:00']])('does not read "%s"', value => {
    expect(fromLocalInput(value)).toBeNull();
  });
});
