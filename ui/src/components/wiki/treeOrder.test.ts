import { describe, expect, it } from 'vitest';
import { neighbour, treeOrder } from './treeOrder';

const page = (id: string, parentId: string | null) => ({ id, parentId, title: id, position: 0, icon: '' });

describe('treeOrder', () => {
  it('lists each page before the pages below it', () => {
    const pages = [page('a', null), page('c', null), page('b', 'a'), page('d', 'b')];

    expect(treeOrder(pages)).toEqual(['a', 'b', 'd', 'c']);
  });

  it('lists nothing for no pages, and leaves out pages that lead nowhere', () => {
    expect(treeOrder([])).toEqual([]);
    expect(treeOrder([page('x', 'gone')])).toEqual([]);
  });
});

describe('neighbour', () => {
  const order = ['a', 'b', 'c'];

  it('steps forward and back', () => {
    expect(neighbour(order, 'b', 1)).toBe('c');
    expect(neighbour(order, 'b', -1)).toBe('a');
  });

  it('stops at the ends', () => {
    expect(neighbour(order, 'c', 1)).toBeUndefined();
    expect(neighbour(order, 'a', -1)).toBeUndefined();
  });

  it('starts at the first page when none is open', () => {
    expect(neighbour(order, undefined, 1)).toBe('a');
    expect(neighbour(order, undefined, -1)).toBeUndefined();
    expect(neighbour(order, 'gone', 1)).toBe('a');
  });
});
