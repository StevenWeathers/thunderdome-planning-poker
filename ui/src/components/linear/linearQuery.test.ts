import { describe, expect, it } from 'vitest';
import { buildLinearQuery, defaultLinearFilters, parseLabels } from './linearQuery';

describe('buildLinearQuery', () => {
  it('has nothing to search until a team is chosen', () => {
    expect(buildLinearQuery(defaultLinearFilters())).toBe('');
  });

  it('writes the choices as the parts of a query string', () => {
    const parts = new URLSearchParams(
      buildLinearQuery({
        ...defaultLinearFilters(),
        team: 'ENG',
        state: 'closed',
        assignee: 'none',
        labels: 'bug, help wanted',
        project: 'Web app',
        text: 'login & more',
        sort: 'updatedAt',
      }),
    );

    expect(Object.fromEntries(parts)).toEqual({
      team: 'ENG',
      state: 'closed',
      assignee: 'none',
      labels: 'bug,help wanted',
      project: 'Web app',
      text: 'login & more',
      sort: 'updatedAt',
    });
  });

  it('leaves out what is not chosen', () => {
    const parts = new URLSearchParams(buildLinearQuery({ ...defaultLinearFilters(), team: 'ENG' }));
    expect([...parts.keys()].sort()).toEqual(['sort', 'state', 'team']);
  });
});

describe('parseLabels', () => {
  it('names each label once', () => {
    expect(parseLabels('bug, ui , bug,,')).toEqual(['bug', 'ui']);
  });
});
