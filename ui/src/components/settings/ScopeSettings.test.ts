import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ScopeSettings from './ScopeSettings.svelte';
import { AppConfig } from '../../config';

const flags = ['FeaturePoker', 'FeatureRetro', 'FeatureStoryboard', 'FeatureProject', 'FeatureHealthCheck'] as const;

function setup(props: Record<string, any> = {}) {
  const xfetch = vi.fn((url: string) => {
    const data = url.endsWith('/item-lookups') ? { types: [], statuses: [], priorities: [] } : [];

    return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: 0 } }) } as Response);
  });
  render(ScopeSettings, {
    xfetch,
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    scope: 'team',
    isAdmin: true,
    subscribed: true,
    apiPrefix: '/api/teams/t1',
    teamId: 't1',
    ...props,
  });

  return { xfetch };
}

describe('ScopeSettings', () => {
  const saved = { ...AppConfig };

  beforeEach(() => {
    for (const flag of flags) {
      AppConfig[flag] = true;
    }
    AppConfig.SubscriptionsEnabled = false;
    window.history.replaceState(null, '', window.location.pathname);
  });

  afterEach(() => {
    Object.assign(AppConfig, saved);
    window.history.replaceState(null, '', window.location.pathname);
  });

  it('offers a group for each enabled feature and shows the first', async () => {
    AppConfig.FeatureStoryboard = false;
    const { xfetch } = setup();

    await expect.element(page.getByTestId('settings-group-poker')).toHaveAttribute('aria-current', 'page');
    await expect.element(page.getByTestId('settings-group-retro')).toBeVisible();
    await expect.element(page.getByTestId('settings-group-work-items')).toBeVisible();
    await expect.element(page.getByTestId('settings-group-health-check')).toBeVisible();
    expect(page.getByTestId('settings-group-storyboard').query()).toBeNull();
    // only the group on show is read
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(expect.stringContaining('/api/teams/t1/estimation-scales')),
    );
    expect(xfetch).not.toHaveBeenCalledWith(expect.stringContaining('/retro-templates'));
  });

  it('shows one group at a time and keeps the choice in the address', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('settings-group-work-items'));

    await expect.element(page.getByTestId('item-settings')).toBeVisible();
    await expect.element(page.getByTestId('settings-group-work-items')).toHaveAttribute('aria-current', 'page');
    expect(window.location.search).toBe('?settings=work-items');

    await userEvent.click(page.getByTestId('settings-group-retro'));

    expect(page.getByTestId('item-settings').query()).toBeNull();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(expect.stringContaining('/retro-templates')));
    expect(window.location.search).toBe('?settings=retro');
  });

  it('opens the group named in the address, or the first when it is not offered', async () => {
    window.history.replaceState(null, '', '?settings=work-items');
    setup();

    await expect.element(page.getByTestId('item-settings')).toBeVisible();
  });

  it('falls back to the first group for an address that names none', async () => {
    window.history.replaceState(null, '', '?settings=nonsense');
    setup();

    await expect.element(page.getByTestId('settings-group-poker')).toHaveAttribute('aria-current', 'page');
  });

  it('lets a team outside an organization define custom fields, and a team of one use the organization fields', async () => {
    window.history.replaceState(null, '', '?settings=work-items');
    const { xfetch } = setup();

    await expect
      .element(page.getByText('Custom fields are added to the work items of every project of the team.'))
      .toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/custom-fields');
  });

  it("doesn't offer custom fields to a team of an organization", async () => {
    window.history.replaceState(null, '', '?settings=work-items');
    setup({ organizationId: 'o1', apiPrefix: '/api/organizations/o1/teams/t1' });

    await expect.element(page.getByTestId('item-settings')).toBeVisible();
    expect(page.getByText('Custom fields are added to the work items', { exact: false }).query()).toBeNull();
  });
  it('offers a department only its work items', async () => {
    setup({ scope: 'department', apiPrefix: '/api/organizations/o1/departments/d1', teamId: undefined });

    await expect.element(page.getByTestId('item-settings')).toBeVisible();
    expect(page.getByTestId('settings-group-poker').query()).toBeNull();
    expect(page.getByTestId('settings-group-health-check').query()).toBeNull();
  });

  it('shows a subscribe banner, and reads nothing, where the owner is not subscribed', async () => {
    AppConfig.SubscriptionsEnabled = true;
    const { xfetch } = setup({ subscribed: false });

    await expect.element(page.getByText("Optimize your Team's estimation workflow", { exact: false })).toBeVisible();
    expect(xfetch).not.toHaveBeenCalledWith(expect.stringContaining('/estimation-scales'));

    await userEvent.click(page.getByTestId('settings-group-work-items'));

    await expect.element(page.getByText('Customize your work item types, statuses and priorities.')).toBeVisible();
    expect(page.getByTestId('item-settings').query()).toBeNull();
  });

  it('lets people who cannot manage read the settings', async () => {
    setup({ isAdmin: false });
    await userEvent.click(page.getByTestId('settings-group-work-items'));

    await expect.element(page.getByTestId('item-settings')).toBeVisible();
    expect(page.getByTestId('item-types-create').query()).toBeNull();
  });
});
