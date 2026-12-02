import { afterEach, describe, expect, it } from 'vitest';
import {
  emptyItemFilters,
  filtersFromAddress,
  filtersOfView,
  sameFilters,
  setFilters,
  writeFiltersToAddress,
} from './itemFilters';

afterEach(() => {
  writeFiltersToAddress(emptyItemFilters());
  const url = new URL(window.location.href);
  url.searchParams.delete('item');
  window.history.replaceState(null, '', url.pathname + url.search);
});

describe('filters in the address', () => {
  it('reads the filters the address has, and no others', () => {
    const filters = filtersFromAddress('?search=login%20page&reporterId=u1&parentId=p1&limit=5&flagged=true');

    expect(filters).toEqual({
      ...emptyItemFilters(),
      search: 'login page',
      reporterId: 'u1',
      parentId: 'p1',
      flagged: 'true',
    });
  });

  it('leaves out the filters a page does not offer', () => {
    const filters = filtersFromAddress('?typeId=t1&statusId=s1', ['typeId']);

    expect(filters).toEqual({ ...emptyItemFilters(), typeId: 't1' });
  });

  it('writes the filters into the address, keeping what else it says', () => {
    window.history.replaceState(
      null,
      '',
      `${window.location.pathname}${window.location.search}&item=p1:i1`.replace('?&', '?'),
    );
    const before = window.history.length;

    writeFiltersToAddress({ ...emptyItemFilters(), label: 'api', reporterId: 'u1' });

    const query = new URLSearchParams(window.location.search);
    expect(query.get('label')).toBe('api');
    expect(query.get('reporterId')).toBe('u1');
    expect(query.get('item')).toBe('p1:i1');
    // no entry is added for the back button to step through
    expect(window.history.length).toBe(before);

    writeFiltersToAddress({ ...emptyItemFilters(), label: 'api' });

    expect(new URLSearchParams(window.location.search).has('reporterId')).toBe(false);
    expect(new URLSearchParams(window.location.search).get('item')).toBe('p1:i1');
  });

  it('leaves the other filters of the address when a page offers only some', () => {
    writeFiltersToAddress({ ...emptyItemFilters(), typeId: 't1', statusId: 's1' });

    writeFiltersToAddress({ ...emptyItemFilters(), typeId: 't2' }, ['typeId']);

    const query = new URLSearchParams(window.location.search);
    expect(query.get('typeId')).toBe('t2');
    expect(query.get('statusId')).toBe('s1');
  });
});

describe('saved views', () => {
  it('names the filters that are set', () => {
    expect(setFilters({ ...emptyItemFilters(), label: 'api', flagged: 'true' })).toEqual({
      label: 'api',
      flagged: 'true',
    });
    expect(setFilters({ ...emptyItemFilters(), label: 'api', flagged: 'true' }, ['label'])).toEqual({ label: 'api' });
  });

  it('turns back into filters, with those a page does not offer left out', () => {
    expect(filtersOfView({ label: 'api', statusId: 's1' })).toEqual({
      ...emptyItemFilters(),
      label: 'api',
      statusId: 's1',
    });
    expect(filtersOfView({ label: 'api', statusId: 's1' }, ['label'])).toEqual({ ...emptyItemFilters(), label: 'api' });
  });

  it('is the same as the filters when they set the same things', () => {
    const filters = { ...emptyItemFilters(), label: 'api' };

    expect(sameFilters({ label: 'api' }, filters)).toBe(true);
    expect(sameFilters({ label: 'ui' }, filters)).toBe(false);
    expect(sameFilters({ label: 'api', flagged: 'true' }, filters)).toBe(false);
    expect(sameFilters({ label: 'api', flagged: 'true' }, filters, ['label'])).toBe(true);
  });
});
