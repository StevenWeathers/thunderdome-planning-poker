import { describe, expect, it } from 'vitest';
import { organizationFromAddress, withOrganization } from './myGrowth';

const organizations = [{ id: 'o1' }, { id: 'o2' }];

describe('withOrganization', () => {
  it('adds the organization to the path', () => {
    expect(withOrganization('/goals', 'o 2')).toBe('/goals?organization=o%202');
  });

  it('leaves the path alone without one', () => {
    expect(withOrganization('/goals', '')).toBe('/goals');
  });
});

describe('organizationFromAddress', () => {
  it('opens the organization the address names', () => {
    expect(organizationFromAddress('?organization=o2', organizations)).toBe('o2');
  });

  it.each(['', '?organization=gone', '?organization='])('falls back to the first for "%s"', search => {
    expect(organizationFromAddress(search, organizations)).toBe('o1');
  });

  it('is empty where there are no organizations', () => {
    expect(organizationFromAddress('?organization=o1', [])).toBe('');
  });
});
