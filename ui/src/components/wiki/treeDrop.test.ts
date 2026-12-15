import { describe, expect, it } from 'vitest';
import { dropPlace, isWithin, keyPlace, zoneAt } from './treeDrop';
import type { WikiPageSummary } from '../../types/wiki';

const page = (id: string, parentId: string | null, position: number): WikiPageSummary => ({
  id,
  parentId,
  title: id,
  position,
  icon: '',
});

// a, b (with b1, b2), c
const pages = [page('a', null, 0), page('b', null, 1), page('b1', 'b', 0), page('b2', 'b', 1), page('c', null, 2)];

describe('treeDrop', () => {
  it('tells where over a row something is', () => {
    expect(zoneAt(2, 40)).toBe('before');
    expect(zoneAt(20, 40)).toBe('inside');
    expect(zoneAt(38, 40)).toBe('after');
    expect(zoneAt(5, 0)).toBe('inside');
  });

  it('knows what is below a page', () => {
    expect(isWithin(pages, 'b', 'b2')).toBe(true);
    expect(isWithin(pages, 'b', 'b')).toBe(true);
    expect(isWithin(pages, 'b2', 'b')).toBe(false);
  });

  it.each([
    ['after another at the top', 'a', 'c', 'after', { parentId: null, position: 2 }],
    ['before another at the top', 'c', 'a', 'before', { parentId: null, position: 0 }],
    ['under a page, last', 'a', 'b', 'inside', { parentId: 'b', position: 2 }],
    ['out of its parent, before it', 'b2', 'b', 'before', { parentId: null, position: 1 }],
    ['between its new siblings', 'c', 'b1', 'after', { parentId: 'b', position: 1 }],
    ['past its sibling, which the page itself is not counted in', 'b1', 'b2', 'after', { parentId: 'b', position: 1 }],
  ] as const)('puts a page %s', (_name, drag, over, zone, expected) => {
    expect(dropPlace(pages, drag, over, zone)).toEqual(expected);
  });

  it.each([
    ['onto itself', 'b', 'b', 'inside'],
    ['under one of its subpages', 'b', 'b1', 'inside'],
    ['beside one of its subpages', 'b', 'b2', 'after'],
    ['where it already is', 'b', 'a', 'after'],
    ['last where it is last already', 'b2', 'b', 'inside'],
    ['a page that is not there', 'zzz', 'a', 'before'],
    ['over a page that is not there', 'a', 'zzz', 'before'],
  ] as const)('does not drop a page %s', (_name, drag, over, zone) => {
    expect(dropPlace(pages, drag, over, zone)).toBeNull();
  });

  it('moves a page a step with the keyboard', () => {
    expect(keyPlace(pages, 'b', 'up')).toEqual({ parentId: null, position: 0 });
    expect(keyPlace(pages, 'b', 'down')).toEqual({ parentId: null, position: 2 });
    expect(keyPlace(pages, 'b', 'in')).toEqual({ parentId: 'a', position: 0 });
    expect(keyPlace(pages, 'b2', 'out')).toEqual({ parentId: null, position: 2 });
    expect(keyPlace(pages, 'b1', 'in')).toBeNull();
    expect(keyPlace(pages, 'a', 'up')).toBeNull();
    expect(keyPlace(pages, 'c', 'down')).toBeNull();
    expect(keyPlace(pages, 'a', 'out')).toBeNull();
  });
});
