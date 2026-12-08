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
