import { describe, expect, it } from 'vitest';

import { exportComments, exportGroups, exportItem, htmlToText, reactionCounts } from './retroExportModel';
import type { ExportDetails } from './retroExportModel';

const item = (id: string, groupId: string, extra: object = {}) =>
  ({ id, groupId, userId: 'u1', type: 'worked', content: `Card ${id}`, ...extra }) as any;

const details = (extra: Partial<ExportDetails> = {}): ExportDetails => ({
  items: [],
  actionItems: [],
  users: [
    { id: 'u1', name: 'Ada' },
    { id: 'u2', name: 'Grace' },
  ],
  ...extra,
});

describe('htmlToText', () => {
  it.each([
    ['<p>Ship <strong>it</strong></p>', 'Ship it'],
    ['<p>one</p><p>two</p>', 'one two'],
    ['line<br>break', 'line break'],
    ['<ul><li>a</li><li>b</li></ul>', 'a b'],
    ['plain &amp; simple', 'plain & simple'],
    ['', ''],
  ])('reads %j as %j', (html, text) => {
    expect(htmlToText(html)).toBe(text);
  });

  it('never runs what the HTML holds', () => {
    expect(htmlToText('<img src=x onerror="window.pwned=1">hi<script>window.pwned=1</script>')).toBe('hi');
    expect((window as any).pwned).toBeUndefined();
  });
});

describe('reactionCounts', () => {
  it('counts each reaction', () => {
    expect(reactionCounts([{ reaction: '👍' }, { reaction: '🚀' }, { reaction: '👍' }])).toEqual([
      { reaction: '👍', count: 2 },
      { reaction: '🚀', count: 1 },
    ]);
    expect(reactionCounts()).toEqual([]);
  });
});

describe('who is named', () => {
  const comments = [
    { comment: '<p>Agreed</p>', user_id: 'u2' },
    { comment: '<p></p>', user_id: 'u1' },
  ];

  it('names authors and commenters', () => {
    const retro = details();

    expect(exportItem(retro, item('1', 'g1')).author).toBe('Ada');
    expect(exportComments(retro, comments)).toEqual([{ author: 'Grace', text: 'Agreed' }]);
  });

  it('names nobody in an anonymous retro', () => {
    const retro = details({ anonymousItems: true });

    expect(exportItem(retro, item('1', 'g1')).author).toBeUndefined();
    expect(exportComments(retro, comments)).toEqual([{ author: undefined, text: 'Agreed' }]);
  });

  it('does not name someone who is not in the retro', () => {
    expect(exportItem(details({ users: [] }), item('1', 'g1')).author).toBeUndefined();
  });
});

describe('exportGroups', () => {
  const retro = details({
    groups: [
      { id: 'a', name: '' },
      { id: 'b', name: 'Slow CI' },
      { id: 'c', name: '' },
      { id: 'd', name: '' },
    ],
    items: [item('1', 'a'), item('2', 'b'), item('3', 'c'), item('4', 'c'), item('5', 'd')],
    votes: [
      { groupId: 'a', userId: 'u1', count: 1 },
      { groupId: 'b', userId: 'u1', count: 1 },
      { groupId: 'b', userId: 'u2', count: 2 },
    ],
  });

  it('lists the groups worth it, the most voted first', () => {
    expect(exportGroups(retro).map(g => [g.id, g.votes, g.items.length])).toEqual([
      ['b', 3, 1],
      ['a', 1, 1],
      ['c', 0, 2],
    ]);
  });

  it('leaves out a lone card nobody named or voted for', () => {
    expect(exportGroups(retro).some(g => g.id === 'd')).toBe(false);
  });

  it('titles an unnamed group with its first card', () => {
    expect(exportGroups(retro).find(g => g.id === 'a')?.title).toBe('Card 1');
    expect(exportGroups(retro).find(g => g.id === 'b')?.title).toBe('Slow CI');
  });

  it('shortens a long title', () => {
    const long = details({
      groups: [{ id: 'a', name: '' }],
      items: [item('1', 'a', { content: 'x'.repeat(100) })],
      votes: [{ groupId: 'a', userId: 'u1', count: 1 }],
    });

    expect(exportGroups(long)[0].title).toHaveLength(60);
    expect(exportGroups(long)[0].title.endsWith('…')).toBe(true);
  });

  it('has none for a retro without groups', () => {
    expect(exportGroups(details())).toEqual([]);
  });
});
