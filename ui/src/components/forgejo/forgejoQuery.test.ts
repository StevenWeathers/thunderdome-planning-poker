import { describe, expect, it } from 'vitest';
import { buildForgejoQuery, defaultForgejoFilters, parseLabels } from './forgejoQuery';

describe('buildForgejoQuery', () => {
  it('has nothing to search until a repository is chosen', () => {
    expect(buildForgejoQuery(defaultForgejoFilters())).toBe('');
  });

  it('writes the choices as the parts of a query string', () => {
    const parts = new URLSearchParams(
      buildForgejoQuery({
        ...defaultForgejoFilters(),
        repository: 'acme/widgets',
        state: 'closed',
        assignee: 'me',
        labels: 'bug, help wanted',
        milestone: 'v1',
        text: 'login & more',
      }),
    );

    expect(Object.fromEntries(parts)).toEqual({
      repo: 'acme/widgets',
      state: 'closed',
      assignee: 'me',
      labels: 'bug,help wanted',
      milestone: 'v1',
      text: 'login & more',
    });
  });

  it('leaves out what is not chosen', () => {
    const parts = new URLSearchParams(buildForgejoQuery({ ...defaultForgejoFilters(), repository: 'acme/widgets' }));
    expect([...parts.keys()].sort()).toEqual(['repo', 'state']);
  });
});

describe('parseLabels', () => {
  it('names each label once', () => {
    expect(parseLabels('bug, ui , bug,,')).toEqual(['bug', 'ui']);
  });
});
