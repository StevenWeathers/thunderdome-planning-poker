import { describe, expect, it } from 'vitest';
import {
  defaultColumns,
  defaultLayout,
  groupOf,
  layoutFromAddress,
  layoutFromView,
  layoutQuery,
  layoutValues,
  nextSort,
  parseColumns,
  sameLayout,
  tableColumns,
} from './itemTable';

const lookups = {
  types: [{ id: 't1', name: 'Bug' }],
  statuses: [{ id: 's1', name: 'Ready' }],
  priorities: [{ id: 'p1', name: 'High' }],
} as any;

describe('table layout', () => {
  it('is the list unless the address says table', () => {
    expect(layoutFromAddress('')).toEqual(defaultLayout());
    expect(layoutFromAddress('?sort=title&groupBy=type')).toEqual(defaultLayout());
  });

  it('reads the sort, grouping and columns of a table from the address', () => {
    expect(layoutFromAddress('?layout=table&sort=points&order=desc&groupBy=status&columns=title,key,labels')).toEqual({
      layout: 'table',
      sort: 'points',
      order: 'desc',
      groupBy: 'status',
      columns: ['key', 'title', 'labels'],
    });
  });

  it('ignores a sort, grouping or column it does not know', () => {
    expect(layoutFromAddress('?layout=table&sort=id&groupBy=title&order=up&columns=nope')).toEqual({
      ...defaultLayout(),
      layout: 'table',
    });
  });

  it('keeps the columns in the table order and drops repeats', () => {
    expect(parseColumns('status,key,key,title')).toEqual(['key', 'title', 'status']);
    expect(parseColumns('')).toEqual(defaultColumns);
    expect(tableColumns).toContain('reporter');
  });

  it('offers the score as a column that sorts by it', () => {
    expect(tableColumns).toContain('score');
    expect(parseColumns('title,score')).toEqual(['title', 'score']);
    expect(layoutFromAddress('?layout=table&sort=score&order=desc')).toMatchObject({ sort: 'score', order: 'desc' });
  });

  it('is saved as only what differs from the list', () => {
    expect(layoutValues(defaultLayout())).toEqual({});
    expect(layoutValues({ ...defaultLayout(), layout: 'table' })).toEqual({ layout: 'table' });
    expect(
      layoutValues({ layout: 'table', sort: 'status', order: 'desc', groupBy: 'sprint', columns: ['key', 'title'] }),
    ).toEqual({ layout: 'table', sort: 'status', order: 'desc', groupBy: 'sprint', columns: 'key,title' });
  });

  it('comes back from a saved view as it was saved', () => {
    const layout = {
      layout: 'table',
      sort: 'title',
      order: 'asc',
      groupBy: 'type',
      columns: ['key', 'title'],
    } as const;

    expect(layoutFromView(layoutValues(layout))).toEqual(layout);
    expect(sameLayout(layoutFromView({ assigneeId: 'u1' }), defaultLayout())).toBe(true);
    expect(sameLayout(layoutFromView({ layout: 'table' }), defaultLayout())).toBe(false);
  });

  it('asks the server for a sort and grouping only in a table', () => {
    expect(layoutQuery({ ...defaultLayout(), sort: 'title', groupBy: 'type' })).toEqual({});
    expect(layoutQuery({ ...defaultLayout(), layout: 'table', sort: 'title', order: 'desc', groupBy: 'type' })).toEqual(
      {
        sort: 'title',
        order: 'desc',
        groupBy: 'type',
      },
    );
  });

  it('goes ascending, descending, then back to the rank when a header is pressed again', () => {
    const table = { ...defaultLayout(), layout: 'table' as const };

    expect(nextSort(table, 'title')).toEqual({ sort: 'title', order: 'asc' });
    expect(nextSort({ ...table, sort: 'title', order: 'asc' }, 'title')).toEqual({ sort: 'title', order: 'desc' });
    expect(nextSort({ ...table, sort: 'title', order: 'desc' }, 'title')).toEqual({ sort: '', order: 'asc' });
    expect(nextSort({ ...table, sort: 'title', order: 'desc' }, 'status')).toEqual({ sort: 'status', order: 'asc' });
  });

  it('puts an item in the group of what it is grouped by', () => {
    const item = {
      typeId: 't1',
      statusId: 's1',
      priorityId: null,
      assignees: [
        { id: 'u2', name: 'zed' },
        { id: 'u1', name: 'Amy' },
      ],
      sprintId: null,
      releaseId: 'r1',
      releaseName: 'v1',
      parentId: 'x',
      parentKey: 'APP-1',
      parentTitle: 'Epic',
    } as any;

    expect(groupOf(item, 'type', lookups)).toEqual({ key: 't1', label: 'Bug', empty: '' });
    expect(groupOf(item, 'status', lookups)).toEqual({ key: 's1', label: 'Ready', empty: '' });
    expect(groupOf(item, 'priority', lookups).empty).toBe('priority');
    expect(groupOf(item, 'assignee', lookups).label).toBe('Amy');
    expect(groupOf({ ...item, assignees: [] }, 'assignee', lookups).empty).toBe('assignee');
    expect(groupOf(item, 'sprint', lookups).empty).toBe('sprint');
    expect(groupOf(item, 'release', lookups)).toEqual({ key: 'r1', label: 'v1', empty: '' });
    expect(groupOf(item, 'parent', lookups).label).toBe('APP-1 Epic');
  });
});
