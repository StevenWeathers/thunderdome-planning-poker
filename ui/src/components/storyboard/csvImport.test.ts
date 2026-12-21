import { describe, it, expect } from 'vitest';

import { parseCsv, parseStoryboardCsv } from './csvImport';

describe('parseCsv', () => {
  it('reads quoted fields with commas, doubled quotes and line breaks', () => {
    expect(parseCsv('a,"b, c","say ""hi""","two\nlines"\r\nd,e,f,g')).toEqual([
      ['a', 'b, c', 'say "hi"', 'two\nlines'],
      ['d', 'e', 'f', 'g'],
    ]);
  });

  it('ignores a byte order mark, a missing final newline and blank lines', () => {
    expect(parseCsv('﻿a,b\n\n\nc,d')).toEqual([
      ['a', 'b'],
      ['c', 'd'],
    ]);
  });

  it('keeps empty fields', () => {
    expect(parseCsv('a,,c\n,,')).toEqual([['a', '', 'c']]);
  });
});

describe('parseStoryboardCsv', () => {
  const header = 'Goal,Column,Story,Points,Closed,Color,Link,Release,Assignee,Due,Labels,Criteria';

  it('reads what the CSV export writes', () => {
    const csv = `﻿${header}\n"Sign up","Start","Fill ""form""","5",true,"blue","https://x.test","MVP","Sam","2027-01-02","UI; API","[x] works; [ ] is fast"`;

    const parsed = parseStoryboardCsv(csv);

    expect(parsed).toEqual({
      rows: [
        {
          goal: 'Sign up',
          column: 'Start',
          story: 'Fill "form"',
          points: '5',
          closed: true,
          color: 'blue',
          link: 'https://x.test',
          release: 'MVP',
          assignee: 'Sam',
          due: '2027-01-02',
          labels: ['UI', 'API'],
          criteria: [
            { text: 'works', done: true },
            { text: 'is fast', done: false },
          ],
          activity: '',
        },
      ],
    });
  });

  it('reads the activity of a column', () => {
    expect(parseStoryboardCsv('Activity,Goal,Column,Story\nBuy,G,C,S')).toEqual({
      rows: [expect.objectContaining({ activity: 'Buy' })],
    });
  });

  it('finds the columns by name in any order, and needs only goal, column and story', () => {
    const parsed = parseStoryboardCsv('story,GOAL, Column\nOne,G,C');

    expect(parsed).toEqual({
      rows: [
        expect.objectContaining({ goal: 'G', column: 'C', story: 'One', closed: false, labels: [], criteria: [] }),
      ],
    });
  });

  it('reads a criterion without a box as one that is not done', () => {
    const parsed = parseStoryboardCsv(`${header}\nG,C,S,,,,,,,,,plain text`);

    expect(parsed).toEqual({ rows: [expect.objectContaining({ criteria: [{ text: 'plain text', done: false }] })] });
  });

  it('refuses a file without the columns, or without rows', () => {
    expect(parseStoryboardCsv('Name,Value\na,b')).toEqual({ error: 'columns' });
    expect(parseStoryboardCsv(header)).toEqual({ error: 'empty' });
    expect(parseStoryboardCsv('')).toEqual({ error: 'empty' });
  });
});
