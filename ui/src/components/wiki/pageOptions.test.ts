import { describe, expect, it } from 'vitest';
import { pageOptionLabel, pageOptions } from './pageOptions';

import type { WikiPageSummary } from '../../types/wiki';

const page = (id: string, title: string, parentId: string | null): WikiPageSummary =>
  ({ id, title, parentId, position: 0 }) as WikiPageSummary;

describe('pageOptions', () => {
  it('lists the pages in reading order with their depth', () => {
    const options = pageOptions([page('c', 'Child', 'a'), page('a', 'Parent', null), page('b', 'Other', null)]);

    expect(options.map(option => [option.id, option.depth])).toEqual([
      ['a', 0],
      ['c', 1],
      ['b', 0],
    ]);
    expect(pageOptionLabel(options[1])).toBe('– Child');
  });

  it('has none for a wiki that is not loaded', () => {
    expect(pageOptions(null)).toEqual([]);
    expect(pageOptions(undefined)).toEqual([]);
  });

  it('does not list a page twice or loop on pages that are their own parents', () => {
    const options = pageOptions([page('a', 'A', 'b'), page('b', 'B', 'a'), page('c', 'C', null)]);

    expect(options.map(option => option.id)).toEqual(['c']);
  });
});
