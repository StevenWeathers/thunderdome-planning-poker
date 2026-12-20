import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import MyGrowth from '../MyGrowth.svelte';
import { user } from '../../stores';

const acme = { id: 'o1', name: 'Acme', canWrite: true };
const globex = { id: 'o2', name: 'Globex', canWrite: true };
const person = (name: string) => ({ id: name, name });

const meeting = (fields: object) => ({
  id: 'm',
  otherName: 'Priya',
  requested: false,
  requestedByMe: false,
  canWrite: true,
  nextDate: '',
  lastDate: '',
  openTopics: 0,
  openActions: 0,
  ...fields,
});

const goal = (title: string, fields: object = {}) => ({
  id: title,
  title,
  progress: 0.4,
  status: 'on_track',
  periodStart: '2000-01-01',
  periodEnd: '2999-12-31',
  ...fields,
});

const reviewed = (name: string, fields: object = {}) => ({
  id: name,
  name,
  own: false,
  shared: false,
  acknowledged: false,
  canShare: false,
  ...fields,
});

const cycle = (name: string, periodEnd: string, people: object[]) => ({
  id: name,
  name,
  periodStart: '2026-01-01',
  periodEnd,
  people,
});

const answers: Record<string, unknown> = {
  '/api/my-review-results': [
    cycle('Mid year', '2026-06-30', [reviewed('Ann')]),
    cycle('Annual', '2026-12-31', [reviewed('Sam', { own: true, shared: true }), reviewed('Dan')]),
  ],
  '/api/goal-organizations': [acme],
  '/api/growth-organizations': [acme],
  '/api/competency-organizations': [acme],
  '/api/private-feedback?box=received&limit=3': [
    { id: 'f1', author: person('Priya'), read: false, createdDate: '2026-12-01T12:00:00Z' },
    { id: 'f2', author: null, read: true, createdDate: '2026-11-01T12:00:00Z' },
  ],
  '/api/private-feedback/requests': {
    incoming: [
      { id: 'r1', canAnswer: true },
      { id: 'r2', canAnswer: false },
    ],
    outgoing: [{ id: 'r3', canAnswer: true }],
  },
  '/api/shoutouts?aboutMe=true&limit=3': [
    { id: 's1', kind: 'shoutout', author: person('Jonas'), message: 'Great demo' },
    { id: 's2', kind: 'kudo', author: null, message: '<p>Thanks for <strong>pairing</strong></p>' },
  ],
  '/api/one-on-ones': [
    meeting({ id: 'a', otherName: 'Priya', nextDate: '2027-01-11', openTopics: 2, openActions: 1 }),
    meeting({ id: 'b', otherName: 'Jonas', nextDate: '2027-01-04', openActions: 1 }),
    meeting({ id: 'c', otherName: 'Lee', requested: true, nextDate: '2027-01-01' }),
    meeting({ id: 'd', otherName: 'Ended', canWrite: false, nextDate: '2026-01-01', openActions: 9 }),
  ],
  '/api/organizations/o1/goals': [
    goal('Ship billing'),
    goal('Long over', { periodEnd: '2001-01-01' }),
    goal('Not yet begun', { periodStart: '2998-01-01' }),
  ],
  '/api/organizations/o1/growth': {
    actions: [
      { id: 'a1', title: 'Lead a release', doneDate: '', dueDate: '2027-02-01' },
      { id: 'a2', title: 'Already done', doneDate: '2026-01-01', dueDate: '' },
    ],
  },
};

function setup(changed: Record<string, unknown> = {}) {
  const all = { ...answers, ...changed };
  const xfetch = vi.fn((url: string, _config?: unknown) => {
    const data = all[url];

    return data === undefined || data instanceof Error
      ? Promise.reject([data])
      : Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  render(MyGrowth, { xfetch, router: { route: vi.fn() } });

  return { xfetch };
}

const card = (id: string) => page.getByTestId(`my-growth-${id}`);

describe('MyGrowth overviews', () => {
  beforeEach(() => user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any));
  afterEach(() => user.delete());

  it('shows feedback lately received and requests waiting, without marking any read', async () => {
    const { xfetch } = setup();

    await expect.element(card('private-feedback')).toHaveTextContent('Requests waiting on you: 1');
    await expect.element(card('private-feedback')).toHaveTextContent('Priya');
    await expect.element(card('private-feedback')).toHaveTextContent('New');
    await expect.element(card('private-feedback')).toHaveTextContent('Former member');
    // only reads: nothing is sent anywhere
    expect(xfetch.mock.calls.every(([, config]) => config === undefined)).toBe(true);
  });

  it('shows the latest shoutouts about the person as plain text', async () => {
    setup();

    await expect.element(card('shoutouts')).toHaveTextContent('Jonas: Great demo');
    await expect.element(card('shoutouts')).toHaveTextContent('Thanks for pairing');
    await expect.element(card('shoutouts')).not.toHaveTextContent('<strong>');
  });

  it('shows the next 1:1 and what is open in those still running', async () => {
    setup();

    await expect.element(card('one-on-ones')).toHaveTextContent('Next: Jonas · Jan 4, 2027');
    await expect.element(card('one-on-ones')).toHaveTextContent('Open talking points: 2');
    await expect.element(card('one-on-ones')).toHaveTextContent('Open action items: 2');
    await expect.element(card('one-on-ones')).toHaveTextContent('1:1 requests waiting on you: 1');
  });

  it('passes over a meeting left open in the past for one still to come', async () => {
    setup({
      '/api/one-on-ones': [
        meeting({ otherName: 'Priya', nextDate: '2000-01-03' }),
        meeting({ id: 'b', otherName: 'Jonas', nextDate: '2999-01-07' }),
      ],
    });

    await expect.element(card('one-on-ones')).toHaveTextContent('Next: Jonas');
  });

  it('shows the meeting left open where none is to come', async () => {
    setup({
      '/api/one-on-ones': [
        meeting({ otherName: 'Priya', nextDate: '2000-01-03' }),
        meeting({ id: 'b', otherName: 'Jonas', nextDate: '2001-01-07' }),
      ],
    });

    await expect.element(card('one-on-ones')).toHaveTextContent('Next: Jonas');
  });

  it('says the development overviews failed where no organization can be read', async () => {
    const down = new Error('down');
    setup({
      '/api/goal-organizations': down,
      '/api/growth-organizations': down,
      '/api/competency-organizations': down,
    });

    await expect.element(card('goals')).toHaveTextContent('Couldn’t load an overview');
    await expect.element(card('growth')).toHaveTextContent('Couldn’t load an overview');
  });

  it('shows the last 1:1 where none is planned', async () => {
    setup({
      '/api/one-on-ones': [
        meeting({ lastDate: '2026-11-02' }),
        meeting({ id: 'b', otherName: 'Jonas', lastDate: '2026-12-07' }),
      ],
    });

    await expect.element(card('one-on-ones')).toHaveTextContent('Last: Jonas · Dec 7, 2026');
  });

  it('shows active goals with their progress, and the current focus', async () => {
    setup();

    await expect.element(card('goals')).toHaveTextContent('Active goals: 1');
    await expect.element(card('goals')).toHaveTextContent('Ship billing');
    await expect.element(card('goals').getByRole('progressbar')).toHaveAttribute('aria-valuenow', '40');
    await expect.element(card('goals')).not.toHaveTextContent('Long over');
    await expect.element(card('growth')).toHaveTextContent('Open action items: 1');
    await expect.element(card('growth')).toHaveTextContent('Lead a release');
    await expect.element(card('growth')).not.toHaveTextContent('Already done');
  });

  it('says so where there is nothing yet', async () => {
    setup({
      '/api/private-feedback?box=received&limit=3': [],
      '/api/private-feedback/requests': { incoming: [], outgoing: [] },
      '/api/shoutouts?aboutMe=true&limit=3': [],
      '/api/one-on-ones': [],
      '/api/organizations/o1/goals': [],
      '/api/organizations/o1/growth': { actions: [] },
    });

    await expect.element(card('private-feedback')).toHaveTextContent('Nothing received yet');
    await expect.element(card('shoutouts')).toHaveTextContent('No shoutouts about you yet');
    await expect.element(card('one-on-ones')).toHaveTextContent('No meetings yet');
    await expect.element(card('goals')).toHaveTextContent('No active goals');
    await expect.element(card('growth')).toHaveTextContent('Nothing planned yet');
  });

  it('keeps the link of a card that fails to load, and shows the others', async () => {
    setup({ '/api/one-on-ones': new Error('down') });

    await expect.element(card('one-on-ones')).toHaveTextContent('Couldn’t load an overview');
    await expect
      .element(card('one-on-ones').getByRole('link', { name: '1:1s' }))
      .toHaveAttribute('href', '/one-on-ones');
    await expect.element(card('shoutouts')).toHaveTextContent('Great demo');
  });

  it('shows the development cards of the organization picked', async () => {
    setup({
      '/api/goal-organizations': [acme, globex],
      '/api/organizations/o2/goals': [goal('Globex goal')],
    });
    const picker = page.getByRole('combobox', { name: 'Organization' });

    await expect.element(card('goals')).toHaveTextContent('Ship billing');
    await expect.element(card('growth')).toBeVisible();
    await expect
      .element(card('growth').getByRole('link', { name: 'Growth' }))
      .toHaveAttribute('href', '/growth?organization=o1');

    await userEvent.selectOptions(picker, 'o2');

    await expect.element(card('goals')).toHaveTextContent('Globex goal');
    await expect
      .element(card('goals').getByRole('link', { name: 'Goals' }))
      .toHaveAttribute('href', '/goals?organization=o2');
    // Globex offers neither
    expect(card('growth').query()).toBeNull();
    expect(card('competencies').query()).toBeNull();
  });

  it('shows the most recent review cycle and links to all of them', async () => {
    setup();

    await expect.element(card('review-results')).toHaveTextContent('Annual');
    await expect.element(card('review-results')).toHaveTextContent('Your results · Shared');
    await expect.element(card('review-results')).toHaveTextContent('Dan · Not shared');
    await expect.element(card('review-results')).not.toHaveTextContent('Mid year');
    await expect
      .element(card('review-results').getByRole('link', { name: 'Review results' }))
      .toHaveAttribute('href', '/review-results');
  });

  it('has no review results card where there are none', async () => {
    setup({ '/api/my-review-results': [] });

    await expect.element(card('shoutouts')).toHaveTextContent('Great demo');
    expect(card('review-results').query()).toBeNull();
  });

  it('keeps the review results link when they cannot be read', async () => {
    setup({ '/api/my-review-results': new Error('down') });

    await expect.element(card('review-results')).toHaveTextContent('Couldn’t load an overview');
  });

  it('asks for no organization where there is only one', async () => {
    setup();

    await expect.element(card('goals')).toBeVisible();
    expect(page.getByRole('combobox').query()).toBeNull();
  });
});
