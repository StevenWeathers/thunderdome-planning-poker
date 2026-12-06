import { describe, expect, it } from 'vitest';

import {
  countFilters,
  emptyFilter,
  filterQuery,
  hasNoPersona,
  highlightParts,
  isFiltering,
  matchesFilter,
  NO_PERSONA,
  UNASSIGNED,
  matchesSearch,
  parseFilterQuery,
  searchHits,
} from './filters';
import type { StoryboardColumn, StoryboardGoal, StoryboardRelease, StoryboardStory } from '../../types/storyboard';

const story = (over: Partial<StoryboardStory> = {}): StoryboardStory => ({
  id: 's',
  name: 'Story',
  content: '',
  color: 'gray',
  points: '',
  closed: false,
  link: '',
  status: 'todo',
  notes: [],
  sort_order: 'a',
  comments: [],
  release_id: null,
  ...over,
});

const persona = (id: string) => ({ id, name: id });
const column = (stories: StoryboardStory[], personas: string[] = []) =>
  ({ id: 'c', name: 'Column', sort_order: 'a', personas: personas.map(persona), stories }) as StoryboardColumn;
const goal = (columns: StoryboardColumn[], personas: string[] = []) =>
  ({ id: 'g', name: 'Goal', sort_order: 'a', personas: personas.map(persona), columns }) as StoryboardGoal;
const releases: StoryboardRelease[] = [{ id: 'r1', name: 'MVP', description: '', targetDate: '', sortOrder: 'a' }];

const passes = (s: StoryboardStory, filter: Partial<ReturnType<typeof emptyFilter>>, g = goal([column([s])])) =>
  matchesFilter(s, g, g.columns[0], { ...emptyFilter(), ...filter }, releases);

describe('matchesFilter', () => {
  it('filters by assignee, including no assignee, and by label', () => {
    expect(passes(story({ assignee_id: 'u1' }), { assignee: 'u1' })).toBe(true);
    expect(passes(story({ assignee_id: 'u2' }), { assignee: 'u1' })).toBe(false);
    expect(passes(story(), { assignee: 'u1' })).toBe(false);
    expect(passes(story(), { assignee: UNASSIGNED })).toBe(true);
    expect(passes(story({ assignee_id: 'u1' }), { assignee: UNASSIGNED })).toBe(false);
    expect(passes(story({ label_ids: ['t1', 't2'] }), { label: 't2' })).toBe(true);
    expect(passes(story({ label_ids: ['t1'] }), { label: 't2' })).toBe(false);
    expect(passes(story(), { label: 't2' })).toBe(false);
  });

  it('lets every story through when nothing is filtered', () => {
    expect(passes(story(), {})).toBe(true);
  });

  it('filters by color and by status', () => {
    expect(passes(story({ color: 'red' }), { colors: ['red', 'blue'] })).toBe(true);
    expect(passes(story({ color: 'gray' }), { colors: ['red'] })).toBe(false);
    expect(passes(story({ status: 'in_progress' }), { statuses: ['in_progress'] })).toBe(true);
    expect(passes(story({ status: 'todo' }), { statuses: ['done'] })).toBe(false);
  });

  it('filters by the personas of the column or of its goal', () => {
    const s = story();
    expect(passes(s, { personas: ['p1'] }, goal([column([s], ['p1'])]))).toBe(true);
    expect(passes(s, { personas: ['p1'] }, goal([column([s])], ['p1']))).toBe(true);
    expect(passes(s, { personas: ['p1'] }, goal([column([s], ['p2'])]))).toBe(false);
  });

  it('picks the stories with no persona, with or without others', () => {
    const s = story();
    const bare = goal([column([s])]);
    const spoken = goal([column([s], ['p1'])]);
    expect(passes(s, { personas: [NO_PERSONA] }, bare)).toBe(true);
    expect(passes(s, { personas: [NO_PERSONA] }, spoken)).toBe(false);
    expect(passes(s, { personas: [NO_PERSONA, 'p1'] }, bare)).toBe(true);
    expect(passes(s, { personas: [NO_PERSONA, 'p1'] }, spoken)).toBe(true);
    expect(passes(s, { personas: ['p1'] }, bare)).toBe(false);
  });

  it('tells a column and goal with no persona', () => {
    expect(hasNoPersona(goal([column([])]), column([]))).toBe(true);
    expect(hasNoPersona(goal([column([])], ['p1']), column([]))).toBe(false);
    expect(hasNoPersona(goal([column([])]), column([], ['p1']))).toBe(false);
  });

  it('keeps the no persona choice in the address', () => {
    const filter = { ...emptyFilter(), personas: [NO_PERSONA] };
    const query = filterQuery(filter, '');
    expect(query).toBe('persona=none');
    expect(parseFilterQuery(query).filter.personas).toEqual([NO_PERSONA]);
  });

  it('filters by whether the story has points and a link', () => {
    expect(passes(story({ points: '3' }), { points: 'set' })).toBe(true);
    expect(passes(story({ points: ' ' }), { points: 'set' })).toBe(false);
    expect(passes(story({ points: '' }), { points: 'none' })).toBe(true);
    expect(passes(story({ link: 'https://x.test' }), { link: 'linked' })).toBe(true);
    expect(passes(story({ link: 'https://x.test' }), { link: 'unlinked' })).toBe(false);
    expect(passes(story(), { link: 'unlinked' })).toBe(true);
  });

  it('filters by open or closed', () => {
    expect(passes(story({ closed: true }), { closed: 'open' })).toBe(false);
    expect(passes(story({ closed: true }), { closed: 'closed' })).toBe(true);
    expect(passes(story(), { closed: 'closed' })).toBe(false);
  });

  it('filters by release, counting a release that is gone as unscheduled', () => {
    expect(passes(story({ release_id: 'r1' }), { release: 'r1' })).toBe(true);
    expect(passes(story({ release_id: null }), { release: 'r1' })).toBe(false);
    expect(passes(story({ release_id: null }), { release: 'unscheduled' })).toBe(true);
    expect(passes(story({ release_id: 'gone' }), { release: 'unscheduled' })).toBe(true);
    expect(passes(story({ release_id: 'r1' }), { release: 'unscheduled' })).toBe(false);
  });

  it('needs a story to pass every filter', () => {
    expect(passes(story({ color: 'red', closed: true }), { colors: ['red'], closed: 'open' })).toBe(false);
  });
});

describe('filter counts', () => {
  it('counts the filters that narrow the stories', () => {
    expect(isFiltering(emptyFilter())).toBe(false);
    expect(countFilters({ ...emptyFilter(), colors: ['red', 'blue'], closed: 'open' })).toBe(2);
  });
});

describe('filter query', () => {
  it('writes and reads the filter and search', () => {
    const filter = {
      colors: ['red', 'blue'],
      personas: ['p1'],
      statuses: ['todo' as const, 'done' as const],
      points: 'set' as const,
      link: 'unlinked' as const,
      release: 'unscheduled',
      assignee: 'u1',
      label: 't1',
      closed: 'open' as const,
    };

    const query = filterQuery(filter, ' login ');

    expect(parseFilterQuery(query)).toEqual({ filter, search: 'login' });
  });

  it('leaves nothing in the query for an empty filter and keeps other parameters', () => {
    expect(filterQuery(emptyFilter(), '')).toBe('');
    expect(filterQuery(emptyFilter(), '', 'color=red&other=1')).toBe('other=1');
    expect(filterQuery({ ...emptyFilter(), colors: ['red'] }, '', 'other=1')).toBe('other=1&color=red');
  });

  it('ignores what it does not understand', () => {
    expect(parseFilterQuery('status=blocked&points=lots&closed=maybe&link=x').filter).toEqual(emptyFilter());
    expect(parseFilterQuery('status=todo,blocked').filter.statuses).toEqual(['todo']);
  });
});

describe('search', () => {
  it('matches the name or the text of the content, whatever the case', () => {
    expect(matchesSearch(story({ name: 'Reset Password' }), 'password')).toBe(true);
    expect(matchesSearch(story({ content: '<p>Send an <b>email</b> link</p>' }), 'EMAIL')).toBe(true);
    expect(matchesSearch(story({ content: '<a href="https://password.test">x</a>' }), 'password')).toBe(false);
    expect(matchesSearch(story({ name: 'Reset' }), '  ')).toBe(false);
  });

  it('decodes entities once, so escaped markup stays text', () => {
    const escaped = story({ content: '<p>a &amp;lt;b&amp;gt; &amp; c&nbsp;d</p>' });
    expect(matchesSearch(escaped, '&lt;b&gt;')).toBe(true);
    expect(matchesSearch(escaped, '<b>')).toBe(false);
    expect(matchesSearch(escaped, '& c d')).toBe(true);
  });

  it('lists the hits in board order, leaving out what the filter hides', () => {
    const a = story({ id: 'a', name: 'login a' });
    const b = story({ id: 'b', name: 'login b', color: 'red' });
    const c = story({ id: 'c', name: 'nothing' });
    const goals = [goal([column([a, c]), column([b])])];

    expect(searchHits(goals, 'login', emptyFilter(), releases)).toEqual(['a', 'b']);
    expect(searchHits(goals, 'login', { ...emptyFilter(), colors: ['red'] }, releases)).toEqual(['b']);
    expect(searchHits(goals, '', emptyFilter(), releases)).toEqual([]);
  });
});

describe('highlightParts', () => {
  it('splits the text around each match', () => {
    expect(highlightParts('Login or login', 'LOGIN')).toEqual([
      { text: 'Login', match: true },
      { text: ' or ', match: false },
      { text: 'login', match: true },
    ]);
  });

  it('keeps the text whole without a match', () => {
    expect(highlightParts('Story', 'x')).toEqual([{ text: 'Story', match: false }]);
    expect(highlightParts('Story', '')).toEqual([{ text: 'Story', match: false }]);
  });
});
