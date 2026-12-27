import { describe, it, expect } from 'vitest';

import { buildResults, formatDuration, summarize, toCsv, toMarkdown, type ExportLabels } from './gameResults';

const labels: ExportLabels = {
  story: 'Story',
  type: 'Type',
  referenceId: 'Reference',
  link: 'Link',
  status: 'Status',
  points: 'Points',
  distribution: 'Votes',
  agreement: 'Agreement',
  rounds: 'Rounds',
  timeSpent: 'Time',
  timeSpentSeconds: 'Time (s)',
  rationale: 'Why',
  needsInfo: 'Needs info',
  column: 'Column',
  contested: 'Contested',
  unsized: 'Unsized',
  yes: 'Yes',
  statuses: { pointed: 'Pointed', skipped: 'Skipped', unpointed: 'Not pointed' },
  summary: 'Summary',
  pointed: 'Pointed',
  skipped: 'Skipped',
  unpointed: 'Not pointed',
  totalPoints: 'Total points',
  lowestAgreement: 'Lowest agreement',
  longest: 'Longest',
};

const users = [
  { id: 'a', spectator: false },
  { id: 'b', spectator: false },
  { id: 'c', spectator: false },
  { id: 's', spectator: true },
] as any;
const pointValues = ['1', '3', '5', '13', '?'];
const at = (minute: number) => new Date(Date.UTC(2026, 0, 1, 10, minute)).toISOString();

const story = (id: string, overrides = {}): any => ({
  id,
  name: `Story ${id}`,
  type: 'Story',
  referenceId: '',
  link: '',
  points: '',
  skipped: false,
  votes: [],
  previousRounds: [],
  voteStartTime: '0001-01-01T00:00:00Z',
  voteEndTime: '0001-01-01T00:00:00Z',
  ...overrides,
});
const vote = (warriorId: string, value: string) => ({ warriorId, vote: value });

describe('buildResults', () => {
  it('describes a pointed story from the last round and the earlier ones', () => {
    const [r] = buildResults(
      [
        story('1', {
          points: '5',
          finalRationale: 'went higher',
          votes: [vote('a', '5'), vote('b', '5'), vote('c', '3'), vote('s', '13')],
          voteStartTime: at(10),
          voteEndTime: at(12),
          previousRounds: [{ round: 1, votes: [], voteStartTime: at(0), voteEndTime: at(5) }],
        }),
      ],
      users,
      pointValues,
    );

    expect(r).toMatchObject({
      status: 'pointed',
      points: '5',
      distribution: '3×1, 5×2',
      agreement: 67,
      rounds: 2,
      timeSpentSec: 420,
      rationale: 'went higher',
    });
  });

  it('carries what a story needs, or a check mark without a note', () => {
    const results = buildResults(
      [story('1', { needsInfo: true, needsInfoNote: 'API spec' }), story('2', { needsInfo: true }), story('3')],
      users,
      pointValues,
    );

    expect(results.map(r => r.needsInfo)).toEqual(['API spec', '✓', '']);
  });

  it('marks skipped and unpointed stories, with nothing to say about votes nobody cast', () => {
    const results = buildResults([story('1', { skipped: true }), story('2')], users, pointValues);

    expect(results.map(r => r.status)).toEqual(['skipped', 'unpointed']);
    expect(results[0]).toMatchObject({ distribution: '', agreement: null, rounds: 0, timeSpentSec: null });
  });

  it('leaves out hidden votes and ignores a round that never ended', () => {
    const [r] = buildResults(
      [story('1', { votes: [vote('a', ''), vote('b', '')], voteStartTime: at(0) })],
      users,
      pointValues,
    );

    expect(r).toMatchObject({ distribution: '', agreement: null, rounds: 0, timeSpentSec: null });
  });

  it('gives no time for an async game', () => {
    const [r] = buildResults(
      [story('1', { votes: [vote('a', '3')], voteStartTime: at(0), voteEndTime: at(30) })],
      users,
      pointValues,
      true,
    );

    expect(r.timeSpentSec).toBeNull();
    expect(r.rounds).toBe(1);
  });

  it('carries no voter', () => {
    const results = buildResults(
      [story('1', { points: '3', votes: [vote('a', '3'), vote('b', '3')] })],
      users,
      pointValues,
    );

    expect(JSON.stringify(results)).not.toMatch(/"a"|"b"|warriorId/);
  });
});

describe('summarize', () => {
  const results = buildResults(
    [
      story('1', { points: '3', votes: [vote('a', '3'), vote('b', '3')], voteStartTime: at(0), voteEndTime: at(2) }),
      story('2', {
        points: '1/2',
        votes: [vote('a', '1'), vote('b', '5'), vote('c', '13')],
        voteStartTime: at(0),
        voteEndTime: at(20),
      }),
      story('3', {
        points: '5',
        votes: [vote('a', '5'), vote('b', '5'), vote('c', '3')],
        voteStartTime: at(0),
        voteEndTime: at(9),
      }),
      story('4', { skipped: true }),
      story('5'),
    ],
    users,
    pointValues,
  );

  it('counts the stories and totals the points', () => {
    expect(summarize(results)).toMatchObject({ pointed: 3, skipped: 1, unpointed: 1, totalPoints: 8.5 });
  });

  it('lists the least agreement first, without stories everyone agreed on', () => {
    expect(summarize(results).lowestAgreement.map(r => r.id)).toEqual(['2', '3']);
  });

  it('lists the longest rounds first', () => {
    expect(summarize(results).longest.map(r => [r.id, r.timeSpentSec])).toEqual([
      ['2', 1200],
      ['3', 540],
      ['1', 120],
    ]);
  });
});

describe('formatDuration', () => {
  it.each([
    [null, ''],
    [45, '45s'],
    [95, '1m 35s'],
    [3700, '1h 1m'],
  ])('%s is %s', (seconds, text) => {
    expect(formatDuration(seconds)).toBe(text);
  });
});

describe('toCsv', () => {
  const results = buildResults(
    [
      story('1', { name: 'He said "hi", twice', points: '3', votes: [vote('a', '3')], link: 'https://x.test' }),
      story('2', { name: '=HYPERLINK("http://evil")', skipped: true }),
    ],
    users,
    pointValues,
  );

  it('has a header and a row for each story', () => {
    const lines = toCsv(results, labels).trimEnd().split('\r\n');

    expect(lines[0]).toBe('Story,Type,Reference,Link,Status,Points,Votes,Agreement %,Rounds,Time (s),Why,Needs info');
    expect(lines).toHaveLength(3);
  });

  it('quotes what needs it and keeps spreadsheets from running a cell as a formula', () => {
    const csv = toCsv(results, labels);

    expect(csv).toContain('"He said ""hi"", twice"');
    expect(csv).toContain(`"'=HYPERLINK(""http://evil"")"`);
  });

  it('writes the winning share as a number and leaves unknown times empty', () => {
    expect(toCsv(results, labels)).toContain('https://x.test,Pointed,3,3×1,100,1,,');
  });
});

describe('toMarkdown', () => {
  const results = buildResults(
    [
      story('1', {
        name: 'A | B',
        link: 'https://x.test/a b',
        points: '3',
        finalRationale: 'line\nbreak',
        votes: [vote('a', '3'), vote('b', '5')],
        voteStartTime: at(0),
        voteEndTime: at(3),
      }),
      story('2', { skipped: true }),
    ],
    users,
    pointValues,
  );

  it('summarizes, then tabulates every story', () => {
    const md = toMarkdown('Sprint 12', results, summarize(results), labels);

    expect(md).toContain('# Sprint 12');
    expect(md).toContain('- Pointed: 1');
    expect(md).toContain('- Lowest agreement: A \\| B (50%)');
    expect(md).toContain('| Story | Reference | Points | Votes | Agreement | Rounds | Time | Why |');
    expect(md).toContain('| [A \\| B](https://x.test/a%20b) |  | 3 | 3×1, 5×1 | 50% | 1 | 3m 0s | line break |');
    expect(md).toContain('| Story 2 |  | Skipped |  |  | 0 |  |  |');
  });

  it('leaves the reason column out when no story has one', () => {
    const plain = buildResults([story('1', { points: '3', votes: [vote('a', '3')] })], users, pointValues);

    expect(toMarkdown('G', plain, summarize(plain), labels)).not.toContain('Why');
  });
});

describe('affinity estimation export', () => {
  const results = () =>
    buildResults(
      [
        story('1', { points: '5', affinityColumn: '5', contested: true }),
        story('2', { affinityColumn: '' }),
        story('3', { affinityColumn: '?' }),
      ],
      users,
      pointValues,
      true,
    );

  it('gives each story its column and whether it was contested, without vote statistics', () => {
    expect(toCsv(results(), labels, true).split('\r\n')).toEqual([
      'Story,Type,Reference,Link,Status,Points,Column,Contested,Why,Needs info',
      'Story 1,Story,,,Pointed,5,5,Yes,,',
      'Story 2,Story,,,Not pointed,,Unsized,,,',
      'Story 3,Story,,,Not pointed,,?,,,',
      '',
    ]);
  });

  it('does the same in markdown', () => {
    const markdown = toMarkdown('Backlog', results(), summarize(results()), labels, true);

    expect(markdown).toContain('| Story | Reference | Points | Column | Contested |');
    expect(markdown).toContain('| Story 1 |  | 5 | 5 | Yes |');
    expect(markdown).not.toContain('Agreement');
    expect(markdown).not.toContain('Skipped');
  });
});

it('leaves the statistics of votes on a card out of an affinity game', () => {
  const [r] = buildResults(
    [story('1', { votes: [vote('a', '3'), vote('b', '5')], voteStartTime: at(0), voteEndTime: at(5) })],
    users,
    pointValues,
    false,
    true,
  );

  expect(r.agreement).toBeNull();
  expect(r.timeSpentSec).toBeNull();
  expect(summarize([r])).toMatchObject({ lowestAgreement: [], longest: [] });
});
