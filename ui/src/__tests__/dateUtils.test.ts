import { describe, expect, it } from 'vitest';

import { formatAge, formatDayForInput } from '../dateUtils';

describe('dateUtils', () => {
  describe('formatDayForInput', () => {
    it('formats the day for the selected timezone', () => {
      const instant = new Date('2026-05-01T01:30:00.000Z');

      expect(formatDayForInput(instant, 'UTC')).toBe('2026-05-01');
      expect(formatDayForInput(instant, 'America/Los_Angeles')).toBe('2026-04-30');
    });
  });

  describe('formatAge', () => {
    const now = Date.parse('2030-01-10T12:00:00Z');

    it.each([
      ['2030-01-10T11:59:30Z', 'now'],
      ['2030-01-10T12:05:00Z', 'now'],
      ['2030-01-10T11:55:00Z', '5m ago'],
      ['2030-01-10T11:00:00Z', '1h ago'],
      ['2030-01-09T12:00:01Z', '23h ago'],
      ['2030-01-09T12:00:00Z', '1 day ago'],
      ['2030-01-08T09:00:00Z', '2 days ago'],
    ])('says %s was %s', (timestamp, age) => {
      expect(formatAge(timestamp, 'en', now)).toBe(age);
    });

    it("uses the locale's words", () => {
      expect(formatAge('2030-01-08T12:00:00Z', 'de', now)).toBe('vor 2 Tagen');
    });
  });
});
