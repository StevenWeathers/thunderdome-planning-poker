import { describe, expect, it } from 'vitest';
import { dropMove, statusFor, statusOptions } from './boardDrop';
import type { BoardColumn } from './boardColumns';
import type { ItemLookup, WorkItem } from '../../types/workitem';

const status = (id: string, category: string, extra: Partial<ItemLookup> = {}) =>
  ({ id, category, name: id, hidden: false, ...extra }) as unknown as ItemLookup;
const lookups = {
  statuses: [
    status('todo', 'todo'),
    status('backlog', 'todo'),
    status('doing', 'in_progress'),
    status('old', 'done', { hidden: true }),
  ],
};
const item = (id: string, statusId = 'todo') => ({ id, statusId, typeId: 't' }) as unknown as WorkItem;
const byCategory: BoardColumn = { key: 'todo', category: 'todo' as any, name: 'To do' };

describe('statusFor', () => {
  it('gives a status column its own status', () => {
    const column = { key: 'doing', category: 'in_progress', name: 'Doing', status: lookups.statuses[2] } as BoardColumn;
    expect(statusFor(column, undefined, lookups, [], [])?.id).toBe('doing');
  });

  it('gives a hidden status only to cards that have it', () => {
    const column = { key: 'old', category: 'done', name: 'Old', status: lookups.statuses[3] } as BoardColumn;
    expect(statusFor(column, item('1', 'todo'), lookups, [], [])).toBeUndefined();
    expect(statusFor(column, item('1', 'old'), lookups, [], [])?.id).toBe('old');
  });

  it('gives a category column the first status that is not backlog', () => {
    expect(statusFor(byCategory, undefined, lookups, [], [])?.id).toBe('todo');
    expect(statusFor(byCategory, undefined, lookups, [], ['todo'])?.id).toBe('backlog');
  });
});

describe('statusOptions', () => {
  it('lists hidden statuses only for the card using one', () => {
    expect(statusOptions(item('1'), lookups, []).map(s => s.id)).toEqual(['todo', 'backlog', 'doing']);
    expect(statusOptions(item('1', 'old'), lookups, []).map(s => s.id)).toContain('old');
  });
});

describe('dropMove', () => {
  const a = item('a');
  const b = item('b');
  const c = item('c');
  const columnOf = (each: WorkItem) => each.statusId;
  const status2 = () => lookups.statuses[0];

  it('is null when dropped back in place', () => {
    expect(dropMove(b, 'b', [a, b, c], byCategory, [a, b, c], columnOf, status2)).toBeNull();
  });

  it('asks for the neighbours when reordered', () => {
    expect(dropMove(c, 'c', [c, a, b], byCategory, [a, b, c], columnOf, status2)).toEqual({
      itemId: 'c',
      move: { statusId: '', afterId: '', beforeId: 'a' },
    });
  });

  it('asks for the status of the column when it changed column', () => {
    const moved = item('m', 'doing');
    expect(dropMove(moved, 'm', [a, moved], byCategory, [moved], columnOf, status2)).toEqual({
      itemId: 'm',
      move: { statusId: 'todo', afterId: 'a', beforeId: '' },
    });
  });

  it('is null when the card is not among those dropped', () => {
    expect(dropMove(a, 'zzz', [b], byCategory, [a], columnOf, status2)).toBeNull();
  });
});
