import { describe, expect, it, vi } from 'vitest';
import { childrenToMove, cloneTitle, offersAfterSave, sendInPages, type ChildrenOffer } from './childrenToMove';
import type { WorkItem } from '../../types/workitem';

const child = (id: string, extra: Partial<WorkItem> = {}) =>
  ({ id, releaseId: null, sprintId: null, archivedAt: null, ...extra }) as unknown as WorkItem;

describe('childrenToMove', () => {
  it('offers those in none or in the one left, not archived or already there', () => {
    const children = [
      child('a'),
      child('b', { releaseId: 'old' }),
      child('c', { releaseId: 'other' }),
      child('d', { archivedAt: 'x' } as any),
      child('e', { releaseId: 'new' }),
    ];
    expect(childrenToMove(children, 'old', 'new').map(each => each.id)).toEqual(['a', 'b']);
  });
});

describe('offersAfterSave', () => {
  const children = [child('a'), child('b')];
  const before = { releaseId: null, sprintId: null };
  const after = { releaseId: 'r', sprintId: null, releaseName: 'v1', sprintName: '' };

  it('offers the children for a changed release', () => {
    expect(offersAfterSave(before, after, { releaseId: 'r' }, children, [])).toEqual([
      { field: 'releaseId', itemIds: ['a', 'b'], groupId: 'r', name: 'v1' },
    ]);
  });

  it('offers nothing for a field not saved or not changed, or without children', () => {
    expect(offersAfterSave(before, after, { title: 'x' }, children, [])).toEqual([]);
    expect(offersAfterSave(after, after, { releaseId: 'r' }, children, [])).toEqual([]);
    expect(offersAfterSave(before, after, { releaseId: 'r' }, [], [])).toEqual([]);
  });

  it('replaces a waiting offer for the field saved and keeps the other', () => {
    const waiting: ChildrenOffer[] = [
      { field: 'releaseId', itemIds: ['z'], groupId: 'x', name: 'old' },
      { field: 'sprintId', itemIds: ['y'], groupId: 's', name: 'sp' },
    ];
    const result = offersAfterSave(before, after, { releaseId: 'r' }, children, waiting);
    expect(result.map(offer => [offer.field, offer.groupId])).toEqual([
      ['sprintId', 's'],
      ['releaseId', 'r'],
    ]);
  });

  it('drops a waiting offer when the field is saved back with nothing to move', () => {
    const waiting: ChildrenOffer[] = [{ field: 'releaseId', itemIds: ['z'], groupId: 'x', name: 'old' }];
    expect(offersAfterSave(after, after, { releaseId: 'r' }, children, waiting)).toEqual([]);
  });

  it('names a removed release as none', () => {
    const result = offersAfterSave(
      { releaseId: 'r', sprintId: null },
      { releaseId: null, sprintId: null, releaseName: undefined as any, sprintName: '' },
      { releaseId: '' },
      [child('a', { releaseId: 'r' })],
      [],
    );
    expect(result).toEqual([{ field: 'releaseId', itemIds: ['a'], groupId: '', name: '' }]);
  });
});

describe('sendInPages', () => {
  it('sends a page at a time', async () => {
    const send = vi.fn(() => Promise.resolve());
    expect(await sendInPages(['1', '2', '3', '4', '5'], 2, send)).toEqual({ moved: 5, failed: false });
    expect(send.mock.calls.map(call => (call as unknown as string[][])[0])).toEqual([['1', '2'], ['3', '4'], ['5']]);
  });

  it('answers how many went before a request failed, and stops', async () => {
    const send = vi
      .fn()
      .mockResolvedValueOnce(undefined)
      .mockRejectedValueOnce(new Error('no'))
      .mockResolvedValue(undefined);
    expect(await sendInPages(['1', '2', '3', '4', '5'], 2, send)).toEqual({ moved: 2, failed: true });
    expect(send).toHaveBeenCalledTimes(2);
  });

  it('sends nothing for no IDs', async () => {
    const send = vi.fn();
    expect(await sendInPages([], 2, send)).toEqual({ moved: 0, failed: false });
    expect(send).not.toHaveBeenCalled();
  });
});

describe('cloneTitle', () => {
  it('keeps a short title and cuts a long one by characters', () => {
    expect(cloneTitle('Copy of x')).toBe('Copy of x');
    expect(cloneTitle('a'.repeat(300))).toHaveLength(255);
    expect(cloneTitle('😀'.repeat(300), 3)).toBe('😀😀😀');
  });
});
