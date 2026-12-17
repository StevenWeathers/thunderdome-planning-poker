import { describe, expect, it } from 'vitest';
import { crossItemsCsv, groupOf } from './crossItems';

const item = (over: Record<string, unknown> = {}) =>
  ({
    id: 'i1',
    itemKey: 'APP-1',
    title: 'Checkout, "fails"',
    projectName: 'Storefront',
    type: { name: 'bug' },
    status: { name: 'in_progress' },
    priority: null,
    assignees: [{ name: 'Ada' }, { name: 'Grace' }],
    storyPoints: '5',
    labels: ['web', 'urgent'],
    startDate: '',
    endDate: '',
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-02T00:00:00Z',
    ...over,
  }) as any;

describe('crossItemsCsv', () => {
  it('writes a row for each item, quoting what needs it', () => {
    const lines = crossItemsCsv([item()]).split('\r\n');
    expect(lines[0]).toBe(
      'Key,Title,Project,Type,Status,Priority,Assignees,Story points,Sprint,Release,Labels,Start date,End date,Created,Updated',
    );
    expect(lines[1]).toBe(
      'APP-1,"Checkout, ""fails""",Storefront,bug,in_progress,,Ada; Grace,5,,,web; urgent,,,2026-01-01T00:00:00Z,2026-01-02T00:00:00Z',
    );
  });

  it('makes a cell that starts like a formula text', () => {
    const csv = crossItemsCsv([item({ title: '=HYPERLINK("http://evil")' }), item({ title: '@SUM(A1)' })]);
    expect(csv).toContain(`"'=HYPERLINK(""http://evil"")"`);
    expect(csv).toContain(`'@SUM(A1)`);
  });
});

describe('groupOf', () => {
  it('names the group an item is under', () => {
    expect(groupOf(item(), 'project')).toBe('Storefront');
    expect(groupOf(item(), 'assignee')).toBe('Ada');
    expect(groupOf(item(), 'priority')).toBe('');
    expect(groupOf(item(), '')).toBe('');
  });
});
