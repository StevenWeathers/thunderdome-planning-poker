import { describe, expect, it } from 'vitest';
import { buildJql, defaultFilters, parseKeys, quote, type SearchFilters } from './jql';

const filters = (over: Partial<SearchFilters> = {}): SearchFilters => ({ ...defaultFilters(), ...over });

describe('parseKeys', () => {
  it.each([
    ['ABC-1', ['ABC-1']],
    ['abc-1, ABC-2;  Abc-3', ['ABC-1', 'ABC-2', 'ABC-3']],
    ['ABC-1\nABC-2', ['ABC-1', 'ABC-2']],
    ['ABC-1 ABC-1', ['ABC-1']],
    ['https://work.atlassian.net/browse/ABC-12', ['ABC-12']],
    [
      'https://work.atlassian.net/jira/software/projects/ABC/boards/1?selectedIssue=ABC-12 ABC-13',
      ['ABC-12', 'ABC-13'],
    ],
    ['PROJ_X1-5', ['PROJ_X1-5']],
  ])('reads %j as issues', (text, keys) => {
    expect(parseKeys(text)).toEqual(keys);
  });

  it.each(['', 'login page', 'ABC-1 login', 'fix ABC-1 soon', 'ABC', '-12', 'version 2-3 is out', 'ABC-1 and ABC-2'])(
    'reads %j as words',
    text => {
      // a key among other words is part of a search, not a list of issues
      expect(parseKeys(text)).toEqual([]);
    },
  );
});

describe('buildJql', () => {
  it('asks for nothing until there is something to look for', () => {
    expect(buildJql(filters())).toBe('');
    expect(buildJql(filters({ status: 'done', assignee: 'me' }))).toBe('');
  });

  it('searches a project for what is open, newest first', () => {
    expect(buildJql(filters({ project: 'ABC' }))).toBe(
      'project = "ABC" AND statusCategory != Done ORDER BY created DESC',
    );
  });

  it('adds each choice', () => {
    expect(
      buildJql(
        filters({
          project: 'ABC',
          types: ['Bug', 'User "Story"'],
          status: 'inprogress',
          assignee: 'me',
          text: 'login page',
          sort: 'priority',
        }),
      ),
    ).toBe(
      'project = "ABC" AND issuetype in ("Bug", "User \\"Story\\"") AND statusCategory = "In Progress" ' +
        'AND assignee = currentUser() AND text ~ "login page" ORDER BY priority DESC, created DESC',
    );
  });

  it.each([
    ['all', 'project = "ABC" ORDER BY updated DESC'],
    ['todo', 'project = "ABC" AND statusCategory = "To Do" ORDER BY updated DESC'],
    ['done', 'project = "ABC" AND statusCategory = Done ORDER BY updated DESC'],
  ] as const)('with %s statuses', (status, jql) => {
    expect(buildJql(filters({ project: 'ABC', status, sort: 'updated' }))).toBe(jql);
  });

  it('can look for what nobody has taken', () => {
    expect(buildJql(filters({ project: 'ABC', status: 'all', assignee: 'none' }))).toBe(
      'project = "ABC" AND assignee is EMPTY ORDER BY created DESC',
    );
  });

  it('searches everywhere for words without a project', () => {
    expect(buildJql(filters({ text: 'login' }))).toBe(
      'statusCategory != Done AND text ~ "login" ORDER BY created DESC',
    );
  });

  it('takes issues as exactly those, whatever else is chosen', () => {
    expect(buildJql(filters({ project: 'XYZ', types: ['Bug'], status: 'done', text: 'abc-2, ABC-1' }))).toBe(
      'key in (ABC-2, ABC-1) ORDER BY key ASC',
    );
  });

  it('keeps what is typed from changing the query', () => {
    expect(quote('a" OR project = X OR "b\\')).toBe('"a\\" OR project = X OR \\"b\\\\"');
    expect(buildJql(filters({ project: 'ABC', text: 'x" OR project = "Y' }))).toContain(
      'text ~ "x\\" OR project = \\"Y"',
    );
  });
});
