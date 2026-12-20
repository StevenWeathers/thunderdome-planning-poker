import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import DirectionCard from './DirectionCard.svelte';
import { rememberScopeFeatures } from '../settings/featureVisibility.svelte';
import { AppConfig } from '../../config';

const objective = (id: string, title: string, more: object = {}) => ({
  id,
  title,
  status: 'on_track',
  progress: 0.4,
  context: false,
  ...more,
});
const initiative = (id: string, title: string, status: string, more: object = {}) => ({
  id,
  title,
  status,
  progress: 0.5,
  ...more,
});

// each test has an organization of its own, as what one hides is remembered
function setup(id: string, { values = true, objectives = true, initiatives = true, failing = false } = {}) {
  const xfetch = vi.fn((url: string) => {
    let data: unknown = [];
    if (url === '/api/shoutouts/audiences') {
      data = [
        { type: 'organization', id: 'other', name: 'Other', values: [{ id: 'v9', name: 'Elsewhere' }] },
        { type: 'organization', id, name: 'Acme', values: values ? [{ id: 'v1', name: 'Be kind' }] : [] },
        { type: 'team', id, name: 'A team', values: [{ id: 'v8', name: 'Team only' }] },
      ];
    } else if (url.includes('/objectives?')) {
      if (failing) return Promise.reject([new Error('nope'), { status: 500 }]);
      data = objectives
        ? [
            objective('o1', 'Grow revenue'),
            objective('o2', 'Department goal', { departmentId: 'd1' }),
            objective('o3', 'Team goal', { teamId: 't1' }),
          ]
        : [];
    } else if (url.endsWith('/initiatives')) {
      data = initiatives
        ? [
            initiative('i1', 'New billing', 'at_risk'),
            initiative('i2', 'Someday', 'planned'),
            initiative('i3', 'Shipped', 'done'),
            initiative('i4', 'Team effort', 'on_track', { teamId: 't1' }),
          ]
        : [];
    }

    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(DirectionCard, { xfetch, notifications, organizationId: id });

  return { xfetch, notifications };
}

const card = () => page.getByRole('region', { name: 'Direction' });
const link = (name: string) => page.getByRole('link', { name, exact: true });

describe('DirectionCard', () => {
  const flags = { ...AppConfig };

  beforeEach(() => {
    Object.assign(AppConfig, { FeatureProject: true });
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2027, 4, 20));
  });
  afterEach(() => {
    vi.useRealTimers();
    Object.assign(AppConfig, flags);
  });

  it("shows the organization's values, current objectives and active initiatives, linked", async () => {
    const { xfetch } = setup('a1');

    await expect.element(card()).toHaveTextContent('Be kind');
    await expect.element(card()).not.toHaveTextContent(/Elsewhere|Team only/);
    await expect.element(link('Grow revenue')).toHaveAttribute('href', '/organization/a1/objectives/o1');
    await expect.element(link('New billing')).toHaveAttribute('href', '/organization/a1/initiatives/i1');
    await expect.element(card()).toHaveTextContent('40%');
    await expect.element(card()).not.toHaveTextContent(/Department goal|Team goal|Someday|Shipped|Team effort/);
    await expect.element(link('Company values')).toHaveAttribute('href', '/organization/a1/shoutouts');
    await expect.element(link('Objectives')).toHaveAttribute('href', '/organization/a1/objectives');
    await expect.element(link('Initiatives')).toHaveAttribute('href', '/organization/a1/initiatives');
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/a1/objectives?periodFrom=2027-05-20&periodTo=2027-05-20');
  });

  it('leaves out what the organization has hidden', async () => {
    rememberScopeFeatures('/api/organizations/a2', { hidden: ['companyValues', 'initiatives'], inherited: [] });
    setup('a2');

    await expect.element(card()).toHaveTextContent('Grow revenue');
    await expect.element(card()).not.toHaveTextContent(/Company values|Be kind|Initiatives|New billing/);
  });

  it('leaves out objectives and shoutout values when those are hidden', async () => {
    rememberScopeFeatures('/api/organizations/a6', { hidden: ['shoutouts', 'objectives'], inherited: [] });
    setup('a6');

    await expect.element(card()).toHaveTextContent('New billing');
    await expect.element(card()).not.toHaveTextContent(/Company values|Be kind|Objectives|Grow revenue/);
  });

  it('asks nothing of features the instance does not have', async () => {
    Object.assign(AppConfig, { FeatureProject: false });
    const { xfetch } = setup('a3');

    await expect.element(card()).toHaveTextContent('Be kind');
    await expect.element(card()).not.toHaveTextContent(/Objectives|Initiatives/);
    expect(xfetch.mock.calls.map(([url]) => url)).toEqual(['/api/shoutouts/audiences']);
  });

  it('is not shown when there is nothing to show', async () => {
    const { xfetch } = setup('a4', { values: false, objectives: false, initiatives: false });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(3));
    await new Promise(resolve => setTimeout(resolve, 50));
    expect(card().query()).toBeNull();
  });

  it('keeps what it could load when part of it fails', async () => {
    const { notifications } = setup('a5', { failing: true });

    await expect.element(card()).toHaveTextContent('New billing');
    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith("Failed to get the organization's direction"),
    );
    await expect.element(card()).not.toHaveTextContent('Objectives');
  });
});
