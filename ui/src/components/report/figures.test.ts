import { describe, expect, it } from 'vitest';
import { average, controlLimits } from './figures';
import { localDay, reportCsv } from './reportCsv';

describe('controlLimits', () => {
  it('reaches 2.66 times the average change either side of the average', () => {
    const limits = controlLimits([10, 11, 10, 11, 10]);

    expect(limits.average).toBeCloseTo(10.4);
    expect(limits.upper).toBeCloseTo(10.4 + 2.66);
    expect(limits.lower).toBeCloseTo(10.4 - 2.66);
  });

  it('has no limit below zero, and none for too few values', () => {
    expect(controlLimits([1, 5, 1, 5, 1]).lower).toBe(0);
    expect(controlLimits([1, 5, 1, 5])).toEqual({ average: 3, lower: null, upper: null });
    expect(average([])).toBe(0);
  });
});

describe('reportCsv', () => {
  it('rounds numbers, quotes text and defuses formulas', () => {
    expect(
      reportCsv([
        ['Title', 'Days'],
        ['=SUM(A1), "x"', 1.23456],
        ['none', null],
      ]),
    ).toBe('Title,Days\r\n"\'=SUM(A1), ""x""",1.23\r\nnone,\r\n');
  });

  it("writes the viewer's own day", () => {
    expect(localDay(new Date(2027, 2, 5, 23, 30))).toBe('2027-03-05');
  });
});
