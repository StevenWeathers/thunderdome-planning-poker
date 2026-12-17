import { describe, expect, it } from 'vitest';
import {
  cloneFailure,
  favoritesAfter,
  isReportId,
  lastPosition,
  moveFailure,
  restrictionLeft,
  transferFailure,
  watchesAfter,
} from './wikiRules';
import type { WikiPageSummary } from '../../types/wiki';

const page = (id: string, parentId: string | null, restrictedHere = false) =>
  ({ id, parentId, title: id, restrictedHere }) as unknown as WikiPageSummary;

describe('isReportId', () => {
  it('knows the reports from the pages', () => {
    expect(isReportId('trash')).toBe(true);
    expect(isReportId('links')).toBe(true);
    expect(isReportId('3f2a')).toBe(false);
    expect(isReportId(undefined)).toBe(false);
  });
});

describe('restrictionLeft', () => {
  // a > b(restricted) > c, and d at the top
  const pages = [page('a', null), page('b', 'a', true), page('c', 'b'), page('d', null)];

  it('finds the restricting page a move takes the page out from under', () => {
    expect(restrictionLeft(pages, 'c', null)?.id).toBe('b');
    expect(restrictionLeft(pages, 'c', 'd')?.id).toBe('b');
  });

  it('finds nothing when the restricting page stays above', () => {
    expect(restrictionLeft(pages, 'c', 'b')).toBeUndefined();
    expect(restrictionLeft(pages, 'd', 'b')).toBeUndefined();
  });

  it('finds nothing for a new page or one without a restricted page above', () => {
    expect(restrictionLeft(pages, undefined, null)).toBeUndefined();
    expect(restrictionLeft(pages, 'b', 'd')).toBeUndefined();
  });

  it('survives a loop in the data', () => {
    const loop = [page('x', 'y'), page('y', 'x', true)];
    expect(restrictionLeft(loop, 'x', null)?.id).toBe('y');
  });
});

describe('lastPosition', () => {
  it('counts the pages at the place, not the one moved', () => {
    const pages = [page('a', null), page('b', null), page('c', 'a')];
    expect(lastPosition(pages, null, undefined)).toBe(2);
    expect(lastPosition(pages, null, 'a')).toBe(1);
    expect(lastPosition(pages, 'a', 'c')).toBe(0);
  });
});

describe('failures', () => {
  it('names what a refused move says', () => {
    expect(moveFailure('WIKI_PARENT_INVALID')).toBe('wikiMoveInvalid');
    expect(moveFailure('WIKI_SHARED_ADMIN_ONLY')).toBe('wikiSharedAdminOnly');
    expect(moveFailure('')).toBe('wikiMoveError');
  });

  it('names what a refused copy says', () => {
    expect(cloneFailure('WIKI_SHARED_ADMIN_ONLY', 409)).toBe('wikiSharedAdminOnly');
    expect(cloneFailure('', 409)).toBe('wikiCloneFull');
    expect(cloneFailure('', 500)).toBe('wikiCloneError');
  });

  it.each([
    ['WIKI_FULL', 'wikiTransferFull'],
    ['IMAGE_QUOTA_REACHED', 'wikiTransferImages'],
    ['ATTACHMENT_QUOTA_REACHED', 'wikiTransferFiles'],
    ['ATTACHMENTS_UNAVAILABLE', 'wikiTransferFiles'],
    ['WIKI_PAGE_CHANGED', 'wikiTransferChanged'],
    ['WIKI_TRANSFER_INVALID', 'wikiTransferUnavailable'],
    ['PROJECT_ARCHIVED', 'wikiTransferUnavailable'],
    ['OTHER', 'wikiTransferError'],
  ])('names what a refused transfer says for %s', (code, expected) => {
    expect(transferFailure(code)).toBe(expected);
  });
});

describe('favoritesAfter', () => {
  it('marks and unmarks', () => {
    expect(favoritesAfter(['a'], 'b', true)).toEqual(['a', 'b']);
    expect(favoritesAfter(['a', 'b'], 'a', false)).toEqual(['b']);
  });
});

describe('watchesAfter', () => {
  it('watches with or without the pages below, and stops', () => {
    const start = { a: false };
    expect(watchesAfter(start, 'b', true, true)).toEqual({ a: false, b: true });
    expect(watchesAfter(start, 'a', true, true)).toEqual({ a: true });
    expect(watchesAfter({ a: true }, 'a', false, false)).toEqual({});
    expect(start).toEqual({ a: false });
  });
});
