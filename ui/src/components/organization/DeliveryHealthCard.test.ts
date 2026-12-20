import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import DeliveryHealthCard from './DeliveryHealthCard.svelte';
import { rememberScopeFeatures } from '../settings/featureVisibility.svelte';
import { AppConfig } from '../../config';

const project = (id: string, name: string, health: string, healthDate: string) => ({
  id,
  projectKey: id.toUpperCase(),
  name,
  color: 'blue',
  logoVersion: 0,
  health,
  healthDate,
});
const projects = [
  project('p1', 'Billing', 'off_track', '2027-05-18T12:00:00Z'),
  project('p2', 'Search', 'at_risk', '2027-05-19T12:00:00Z'),
];

// each test has an organization of its own, as what one hides is remembered
function setup(id: string, { data = projects, failing = false } = {}) {
  const xfetch = vi.fn((_url: string) =>
    failing
      ? Promise.reject([new Error('nope'), { status: 500 }])
      : Promise.resolve({ json: () => Promise.resolve({ data }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(DeliveryHealthCard, { xfetch, notifications, organizationId: id });

  return { xfetch, notifications };
}

const card = () => page.getByRole('region', { name: 'Delivery health' });
const settle = () => new Promise(resolve => setTimeout(resolve, 50));

describe('DeliveryHealthCard', () => {
  const flags = { ...AppConfig };

  beforeEach(() => {
    Object.assign(AppConfig, { FeatureProject: true });
  });
  afterEach(() => {
    Object.assign(AppConfig, flags);
  });

  it('lists the projects in trouble in the order given, with their health and its date, linked', async () => {
    const { xfetch } = setup('h1');

    const items = card().getByRole('listitem');
    await expect.element(items.nth(0)).toHaveTextContent('Billing');
    await expect.element(items.nth(0)).toHaveTextContent('Off track');
    await expect
      .element(items.nth(0))
      .toHaveTextContent(new Date(projects[0].healthDate).toLocaleDateString('en', { dateStyle: 'medium' }));
    await expect.element(items.nth(1)).toHaveTextContent('Search');
    await expect.element(items.nth(1)).toHaveTextContent('At risk');
    await expect.element(page.getByRole('link', { name: 'Billing' })).toHaveAttribute('href', '/projects/p1');
    await expect
      .element(page.getByRole('link', { name: 'Projects', exact: true }))
      .toHaveAttribute('href', '/organization/h1/projects');
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/h1/projects-in-trouble');
  });

  it('is not shown when no project is in trouble', async () => {
    const { xfetch } = setup('h2', { data: [] });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await settle();
    expect(card().query()).toBeNull();
  });

  it('is not shown when the organization hides projects', async () => {
    rememberScopeFeatures('/api/organizations/h3', { hidden: ['projects'], inherited: [] });
    const { xfetch } = setup('h3');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await settle();
    expect(card().query()).toBeNull();
  });

  it('asks nothing when the instance does not have projects', async () => {
    Object.assign(AppConfig, { FeatureProject: false });
    const { xfetch } = setup('h4');

    await settle();
    expect(card().query()).toBeNull();
    expect(xfetch.mock.calls.filter(([url]) => url.includes('in-trouble'))).toEqual([]);
  });

  it('says when it could not be loaded', async () => {
    const { notifications } = setup('h5', { failing: true });

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith("Failed to get the organization's delivery health"),
    );
    expect(card().query()).toBeNull();
  });
});
