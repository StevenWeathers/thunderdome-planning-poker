import { describe, expect, it } from 'vitest';
import { buildGitLabQuery, defaultGitLabFilters, parseLabels } from './gitlabQuery';

describe('buildGitLabQuery', () => {
  it('has nothing to search until a project or group is chosen', () => {
    expect(buildGitLabQuery(defaultGitLabFilters())).toBe('');
    expect(buildGitLabQuery({ ...defaultGitLabFilters(), scope: 'group', project: 'acme/widgets' })).toBe('');
  });

  it('writes the choices as the parts of a query string', () => {
    const query = buildGitLabQuery({
      ...defaultGitLabFilters(),
      project: 'acme/team/widgets',
      state: 'closed',
      assignee: 'me',
      labels: 'bug, help wanted',
      milestone: 'v1',
      text: 'login & more',
    });

    const parts = new URLSearchParams(query);
    expect(parts.get('project')).toBe('acme/team/widgets');
    expect(parts.get('state')).toBe('closed');
    expect(parts.get('assignee')).toBe('me');
    expect(parts.get('labels')).toBe('bug,help wanted');
    expect(parts.get('milestone')).toBe('v1');
    expect(parts.get('text')).toBe('login & more');
    expect(parts.get('sort')).toBe('created_at');
    expect(parts.has('group')).toBe(false);
  });

  it('leaves out what is not chosen', () => {
    const parts = new URLSearchParams(buildGitLabQuery({ ...defaultGitLabFilters(), project: 'acme/widgets' }));
    expect([...parts.keys()].sort()).toEqual(['project', 'sort', 'state']);
  });

  it('searches a group without its slashes at the ends', () => {
    const parts = new URLSearchParams(
      buildGitLabQuery({ ...defaultGitLabFilters(), scope: 'group', group: ' /acme/team/ ' }),
    );
    expect(parts.get('group')).toBe('acme/team');
    expect(parts.has('project')).toBe(false);
  });
});

describe('parseLabels', () => {
  it('names each label once', () => {
    expect(parseLabels('bug, ui , bug,,')).toEqual(['bug', 'ui']);
  });
});
