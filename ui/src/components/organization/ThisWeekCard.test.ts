import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ThisWeekCard from './ThisWeekCard.svelte';
import { rememberScopeFeatures, type ScopeFeature } from '../settings/featureVisibility.svelte';
import { formatDayForInput } from '../../dateUtils';
import { AppConfig } from '../../config';

import type { NotificationService } from '../../types/notifications';

const day = (offset: number) => {
  const date = new Date();
  date.setDate(date.getDate() + offset);

  return formatDayForInput(date);
};
const ago = (days: number) => new Date(Date.now() - days * 24 * 60 * 60 * 1000).toISOString();

const holidays = [
  { id: 'h1', name: 'Gone by', date: day(-1), scope: 'organization' },
  { id: 'h2', name: 'Founders day', date: day(0), scope: 'organization' },
  { id: 'h3', name: 'Winter break', date: day(30), scope: 'organization' },
  { id: 'h4', name: 'Far off', date: day(31), scope: 'organization' },
];
const shoutout = (id: string, message: string, createdDate: string, recipients = [{ id: 'u2', name: 'Bo' }]) => ({
  id,
  message,
  createdDate,
  author: { id: 'u1', name: 'Ann' },
  recipients,
});
const shoutouts = [
  shoutout('s1', 'Shipped it', ago(1)),
  shoutout('s2', 'Old news', ago(8)),
  shoutout('s3', 'Nobody named', ago(1), []),
];
const cycle = (id: string, name: string, organizationId: string, more = {}) => ({
  id,
  name,
  organizationId,
  startDate: '2027-01-01',
  endDate: '2027-03-31',
  closed: false,
  project: false,
  ...more,
});

type Data = { holidays?: unknown[]; shoutouts?: unknown[]; cycles?: unknown[]; failing?: string };

// each test has an organization of its own, as what one hides is remembered
function setup(id: string, data: Data = {}) {
  const {
    holidays: days = holidays,
    shoutouts: praise = shoutouts,
    cycles = [
      cycle('c1', 'Q1 reviews', id),
      cycle('c2', 'Closed reviews', id, { closed: true }),
      cycle('c3', 'Elsewhere', 'another'),
      cycle('c4', 'Project peers', id, { project: true, organizationName: 'Billing' }),
    ],
    failing,
  } = data;
  const xfetch = vi.fn((url: string) => {
    if (failing && url.includes(failing)) {
      return Promise.reject([new Error('nope'), { status: 500 }]);
    }
    const body = url.includes('holidays') ? days : url.includes('shoutouts') ? praise : cycles;

    return Promise.resolve({ json: () => Promise.resolve({ data: body }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as unknown as NotificationService;
  render(ThisWeekCard, { xfetch, notifications, organizationId: id });

  return { xfetch, notifications };
}

const hide = (id: string, ...hidden: ScopeFeature[]) =>
  rememberScopeFeatures(`/api/organizations/${id}`, { hidden, inherited: [] });
const card = () => page.getByRole('region', { name: 'This week' });
const settle = () => new Promise(resolve => setTimeout(resolve, 50));

describe('ThisWeekCard', () => {
  const flags = { ...AppConfig };

  beforeEach(() => {
    Object.assign(AppConfig, { FeatureProject: true });
  });
  afterEach(() => {
    Object.assign(AppConfig, flags);
  });

  it('lists the holidays of the next 30 days', async () => {
    const { xfetch } = setup('w1');

    await expect.element(card()).toHaveTextContent('Founders day');
    await expect.element(card()).toHaveTextContent('Winter break');
    await expect.element(card()).not.toHaveTextContent('Gone by');
    await expect.element(card()).not.toHaveTextContent('Far off');
    await expect
      .element(page.getByRole('link', { name: 'Holidays' }))
      .toHaveAttribute('href', '/organization/w1/holidays');
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/w1/holidays');
  });

  it("lists the organization's shoutouts of the last 7 days that name someone", async () => {
    const { xfetch } = setup('w2');

    await expect.element(card()).toHaveTextContent('Shipped it');
    await expect.element(card()).toHaveTextContent('Ann');
    await expect.element(card()).toHaveTextContent('Bo');
    await expect.element(card()).not.toHaveTextContent('Old news');
    await expect.element(card()).not.toHaveTextContent('Nobody named');
    await expect
      .element(page.getByRole('link', { name: 'Shoutouts' }))
      .toHaveAttribute('href', '/organization/w2/shoutouts');
    expect(xfetch).toHaveBeenCalledWith('/api/shoutouts?audienceType=organization&audienceId=w2&limit=10');
  });

  it('lists the open review cycles of this organization the viewer takes part in', async () => {
    setup('w3');

    await expect.element(card()).toHaveTextContent('Q1 reviews');
    await expect.element(card()).not.toHaveTextContent('Closed reviews');
    await expect.element(card()).not.toHaveTextContent('Elsewhere');
    // a project's reviews name the project in place of a period
    await expect.element(card()).toHaveTextContent('Project peers');
    await expect.element(card()).toHaveTextContent('Billing');
    await expect.element(page.getByRole('link', { name: 'Q1 reviews' })).toHaveAttribute('href', '/my-reviews');
  });

  it('is not shown when there is nothing to show', async () => {
    const { xfetch } = setup('w4', { holidays: [], shoutouts: [], cycles: [] });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(3));
    await settle();
    expect(card().query()).toBeNull();
  });

  it('leaves out what the organization hides', async () => {
    hide('w5', 'availability', 'shoutouts');
    setup('w5');

    await expect.element(card()).toHaveTextContent('Q1 reviews');
    await expect.element(card()).not.toHaveTextContent('Founders day');
    await expect.element(card()).not.toHaveTextContent('Shipped it');
  });

  it('is not shown when all its features are hidden', async () => {
    hide('w6', 'availability', 'shoutouts', 'reviews');
    const { xfetch } = setup('w6');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await settle();
    expect(card().query()).toBeNull();
  });

  it('asks for no holidays when the instance does not have availability', async () => {
    Object.assign(AppConfig, { FeatureProject: false });
    const { xfetch } = setup('w7');

    await expect.element(card()).toHaveTextContent('Shipped it');
    expect(xfetch.mock.calls.filter(([url]) => url.includes('holidays'))).toEqual([]);
  });

  it('says once when something could not be loaded, and shows the rest', async () => {
    const { notifications } = setup('w8', { failing: 'shoutouts' });

    await expect.element(card()).toHaveTextContent('Founders day');
    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith("Failed to get what's happening this week"),
    );
    expect(notifications.danger).toHaveBeenCalledTimes(1);
  });
});
