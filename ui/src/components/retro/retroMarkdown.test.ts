import { describe, it, expect } from 'vitest';

import { retroExportFilename, retroToMarkdown, type ExportableRetro } from './retroMarkdown';

const retro = (overrides: Partial<ExportableRetro> = {}): ExportableRetro => ({
  name: 'Sprint 12',
  template: {
    format: {
      columns: [
        { name: 'worked', label: 'Went well', color: 'green', icon: 'smiley' },
        { name: 'improve', label: 'Needs improvement', color: 'red', icon: 'frown' },
      ],
    },
  },
  items: [
    { id: '1', groupId: 'g1', userId: 'u1', type: 'worked', content: 'Fast deploys', tags: ['ci', 'ops'] },
    { id: '2', groupId: 'g2', userId: 'u2', type: 'worked', content: 'Pairing' },
  ],
  actionItems: [
    {
      id: 'a1',
      retroId: 'r1',
      content: 'Write runbook',
      completed: true,
      comments: [],
      assignees: [
        { id: 'u1', name: 'Ada', active: true, avatar: '', gravatarHash: '' },
        { id: 'u2', name: 'Grace', active: true, avatar: '', gravatarHash: '' },
      ],
    },
    { id: 'a2', retroId: 'r1', content: 'Fix flaky test', completed: false, comments: [], assignees: [] },
  ],
  ...overrides,
});

describe('retroToMarkdown', () => {
  it('lists items under their columns, followed by the action items', () => {
    expect(retroToMarkdown(retro(), 'Action Items')).toBe(`# Sprint 12

## Went well

- Fast deploys \\[ci\\] \\[ops\\]
- Pairing

## Needs improvement

## Action Items

- [x] Write runbook — Ada, Grace
- [ ] Fix flaky test
`);
  });

  it.each([
    ['<img src=x> & **bold** `code`', '\\<img src=x\\> \\& \\*\\*bold\\*\\* \\`code\\`'],
    ['[link](http://example.com) | cell', '\\[link\\](http://example.com) \\| cell'],
    ['# not a heading', '\\# not a heading'],
    ['- not a nested list', '\\- not a nested list'],
    ['1. not a numbered list', '1\\. not a numbered list'],
    ['first line\n\n# second line', 'first line\\\n  \\# second line'],
  ])('keeps %j as plain text', (content, expected) => {
    const markdown = retroToMarkdown(
      retro({ items: [{ id: '1', groupId: 'g1', userId: 'u1', type: 'worked', content }] }),
      'Action Items',
    );

    expect(markdown).toContain(`## Went well\n\n- ${expected}\n\n##`);
  });
});

describe('retroToMarkdown action details', () => {
  const withAction = (action: object) =>
    retro({
      actionItems: [
        { id: 'a1', retroId: 'r1', content: 'Fix deploys', completed: false, comments: [], assignees: [], ...action },
      ],
    });

  it('adds the due date and the group the action came from', () => {
    const markdown = retroToMarkdown(withAction({ dueDate: '2027-03-01', groupName: 'Slow CI' }), 'Action Items');

    expect(markdown).toContain('- [ ] Fix deploys (Due date: 2027-03-01; From group: Slow CI)\n');
  });

  it('uses the labels it is given and keeps the group as plain text', () => {
    const markdown = retroToMarkdown(withAction({ groupName: '<b>CI</b>' }), 'Action Items', {
      dueDate: 'Fällig',
      fromGroup: 'Aus Gruppe',
    });

    expect(markdown).toContain('- [ ] Fix deploys (Aus Gruppe: \\<b\\>CI\\</b\\>)\n');
  });

  it('adds nothing for an action without either', () => {
    expect(retroToMarkdown(withAction({}), 'Action Items')).toContain('- [ ] Fix deploys\n');
  });
});

describe('retroExportFilename', () => {
  it.each([
    ['Sprint 12: wrap-up!', 'Sprint_12_wrap-up-retro.md'],
    ['Ретро команды', 'Ретро_команды-retro.md'],
    ['../..', 'retro-retro.md'],
  ])('names the file for %j', (name, expected) => {
    expect(retroExportFilename(name, 'md')).toBe(expected);
  });
});

describe('retroToMarkdown groups, reactions and comments', () => {
  const labels = {
    dueDate: 'Due',
    fromGroup: 'From',
    groupsTitle: 'Groups',
    votes: (n: number) => `${n} votes`,
    cards: (n: number) => `${n} cards`,
    reactionsLabel: 'Reactions',
    commentsLabel: 'Comments',
  };
  const full = (extra: Partial<ExportableRetro> = {}) =>
    retro({
      users: [
        { id: 'u1', name: 'Ada' },
        { id: 'u2', name: 'Grace' },
      ],
      groups: [{ id: 'g1', name: 'Deploys' }],
      votes: [{ groupId: 'g1', userId: 'u1', count: 2 }],
      items: [
        {
          id: '1',
          groupId: 'g1',
          userId: 'u1',
          type: 'worked',
          content: 'Fast deploys',
          reactions: [
            { reaction: '👍', user_id: 'u2' },
            { reaction: '👍', user_id: 'u1' },
          ] as any,
          comments: [{ comment: '<p>Love <em>it</em></p>', user_id: 'u2' }] as any,
        },
      ],
      ...extra,
    });

  it('shows who wrote a card, what it got and what was said', () => {
    const markdown = retroToMarkdown(full(), 'Action Items', labels);

    expect(markdown).toContain('- Fast deploys — Ada\n  - Reactions: 👍 2\n  - Comments — Grace: Love it\n');
  });

  it('lists the groups with their votes and cards', () => {
    const markdown = retroToMarkdown(full(), 'Action Items', labels);

    expect(markdown).toContain('## Groups\n\n### Deploys — 2 votes, 1 cards\n\n- Fast deploys\n\n## Action Items');
  });

  it('keeps authors and commenters out of an anonymous retro', () => {
    const markdown = retroToMarkdown(full({ anonymousItems: true }), 'Action Items', labels);

    expect(markdown).toContain('- Fast deploys\n  - Reactions: 👍 2\n  - Comments — Love it\n');
    expect(markdown).not.toContain('Fast deploys — Ada');
    expect(markdown).not.toContain('Grace: Love');
  });

  it('adds the comments of an action', () => {
    const markdown = retroToMarkdown(
      full({
        actionItems: [
          {
            id: 'a1',
            retroId: 'r1',
            content: 'Fix it',
            completed: true,
            assignees: [],
            comments: [{ comment: '<p>On it</p>', user_id: 'u1' }] as any,
          },
        ],
      }),
      'Action Items',
      labels,
    );

    expect(markdown).toContain('- [x] Fix it\n  - Comments — Ada: On it\n');
  });

  it('keeps comment text from being read as Markdown', () => {
    const markdown = retroToMarkdown(
      full({
        items: [
          {
            id: '1',
            groupId: 'g1',
            userId: 'u1',
            type: 'worked',
            content: 'x',
            comments: [{ comment: '<p># not a heading</p>', user_id: 'u2' }] as any,
          },
        ],
      }),
      'Action Items',
      labels,
    );

    expect(markdown).toContain('Grace: \\# not a heading');
  });

  it('adds nothing without the labels', () => {
    const markdown = retroToMarkdown(full(), 'Action Items');

    expect(markdown).not.toContain('Groups');
    expect(markdown).not.toContain('Reactions');
    expect(markdown).not.toContain('Comments');
  });
});
