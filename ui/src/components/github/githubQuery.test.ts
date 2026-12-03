import { describe, expect, it } from 'vitest';
import { buildGitHubQuery, defaultGitHubFilters, parseLabels, quote, type GitHubFilters } from './githubQuery';

const filters = (over: Partial<GitHubFilters> = {}): GitHubFilters => ({ ...defaultGitHubFilters(), ...over });

describe('buildGitHubQuery', () => {
  it('has nothing to search for until a repository or words are given', () => {
    expect(buildGitHubQuery(filters())).toBe('');
    expect(buildGitHubQuery(filters({ text: '   ', labels: 'bug', status: 'all' }))).toBe('');
  });

  it('searches the open issues of a repository, newest first', () => {
    expect(buildGitHubQuery(filters({ repository: 'acme/widgets' }))).toBe(
      'repo:acme/widgets is:issue is:open sort:created-desc',
    );
  });

  it('puts every choice in the query', () => {
    expect(
      buildGitHubQuery(
        filters({
          repository: 'acme/widgets',
          status: 'closed',
          assignee: 'me',
          labels: 'bug, good first issue',
          text: 'login page',
          sort: 'updated',
        }),
      ),
    ).toBe(
      'repo:acme/widgets is:issue is:closed assignee:@me label:"bug" label:"good first issue" login page ' +
        'sort:updated-desc',
    );
  });

  it.each([
    ['any', 'repo:a/b is:issue is:open sort:created-desc'],
    ['none', 'repo:a/b is:issue is:open no:assignee sort:created-desc'],
  ] as const)('asks for issues assigned to %s', (assignee, expected) => {
    expect(buildGitHubQuery(filters({ repository: 'a/b', assignee }))).toBe(expected);
  });

  it('leaves the status out for any', () => {
    expect(buildGitHubQuery(filters({ repository: 'a/b', status: 'all' }))).toBe('repo:a/b is:issue sort:created-desc');
  });

  it('can search for words in every repository', () => {
    expect(buildGitHubQuery(filters({ text: 'crash on save' }))).toBe(
      'is:issue is:open crash on save sort:created-desc',
    );
  });
});

describe('parseLabels', () => {
  it('reads labels separated by commas, each once', () => {
    expect(parseLabels(' bug,, help wanted , bug ')).toEqual(['bug', 'help wanted']);
    expect(parseLabels('')).toEqual([]);
  });

  it('drops quotes, which a label can not be searched for with', () => {
    expect(parseLabels('"bug", we"ird')).toEqual(['bug', 'weird']);
    expect(quote('a"b')).toBe('"ab"');
  });
});
