import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ScopeFeatures from './ScopeFeatures.svelte';
import TeamPageLayout from '../team/TeamPageLayout.svelte';
import { scopeFeatureVisible } from './featureVisibility.svelte';
import { AppConfig } from '../../config';

const flags = ['FeaturePoker', 'FeatureRetro', 'FeatureStoryboard', 'FeatureProject', 'FeatureHealthCheck'] as const;

function respond(data: unknown) {
  return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
}

describe('ScopeFeatures', () => {
  const saved = { ...AppConfig };

  beforeEach(() => {
    for (const flag of flags) {
      AppConfig[flag] = true;
    }
    AppConfig.FeatureWiki = true;
  });

  afterEach(() => {
    Object.assign(AppConfig, saved);
  });

  function setup(props: Record<string, any> = {}, settings = { hidden: ['wiki'], inherited: ['retro'] }) {
    const xfetch = vi.fn((url: string, config?: { method?: string; body?: any }) =>
      respond(config?.method === 'PUT' ? { hidden: config.body.hidden, inherited: settings.inherited } : settings),
    );
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(ScopeFeatures, {
      xfetch,
      notifications: notifications as any,
      apiPrefix: '/api/teams/scope-test',
      isAdmin: true,
      ...props,
    });

    return { xfetch, notifications };
  }

  it('shows what is hidden, and locks what a parent hides', async () => {
    setup();

    await expect.element(page.getByTestId('scope-feature-poker')).toBeChecked();
    await expect.element(page.getByTestId('scope-feature-wiki')).not.toBeChecked();
    await expect.element(page.getByTestId('scope-feature-retro')).toBeDisabled();
    await expect.element(page.getByTestId('scope-feature-retro')).not.toBeChecked();
    await expect.element(page.getByText('Hidden by a parent', { exact: true })).toBeVisible();
  });

  it('saves the features that are unchecked', async () => {
    const { xfetch, notifications } = setup();

    await expect.element(page.getByTestId('scope-feature-poker')).toBeEnabled();
    await userEvent.click(page.getByTestId('scope-feature-poker'));
    await userEvent.click(page.getByTestId('scope-feature-wiki'));
    await userEvent.click(page.getByTestId('scope-features-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/scope-test/features', {
        method: 'PUT',
        body: { hidden: ['poker'] },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('leaves out the features the instance does not have', async () => {
    AppConfig.FeatureWiki = false;
    AppConfig.FeatureHealthCheck = false;
    setup();

    await expect.element(page.getByTestId('scope-feature-poker')).toBeVisible();
    expect(page.getByTestId('scope-feature-wiki').query()).toBeNull();
    expect(page.getByTestId('scope-feature-healthCheck').query()).toBeNull();
  });

  it('is not shown to those who are not admins', async () => {
    setup({ isAdmin: false });

    expect(page.getByTestId('scope-features').query()).toBeNull();
  });

  it('tells the user when the features can not be had', async () => {
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(ScopeFeatures, {
      xfetch: vi.fn(() => Promise.reject([new Error('failed'), {}])),
      notifications: notifications as any,
      apiPrefix: '/api/teams/scope-test',
      isAdmin: true,
    });

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Error getting visible features'));
  });
});

describe('scope features in the team navigation', () => {
  const saved = { ...AppConfig };

  afterEach(() => {
    Object.assign(AppConfig, saved);
  });

  it('hides what the team hides, and what the instance does not have', async () => {
    AppConfig.FeatureProject = true;
    AppConfig.FeatureHealthCheck = false;
    const original = globalThis.fetch;
    globalThis.fetch = vi.fn(() =>
      Promise.resolve(
        new Response(JSON.stringify({ data: { hidden: ['wiki', 'directory'], inherited: ['objectives'] } }), {
          headers: { 'content-type': 'application/json' },
        }),
      ),
    ) as typeof fetch;

    try {
      render(TeamPageLayout, { teamId: 'nav-team', activePage: 'Team' });

      await vi.waitFor(() => expect(scopeFeatureVisible('/api/teams/nav-team', 'wiki')).toBe(false));
      expect(scopeFeatureVisible('/api/teams/nav-team', 'objectives')).toBe(false);
      expect(scopeFeatureVisible('/api/teams/nav-team', 'initiatives')).toBe(true);
      // the instance flag wins over the setting
      expect(scopeFeatureVisible('/api/teams/nav-team', 'healthCheck')).toBe(false);
    } finally {
      globalThis.fetch = original;
    }
  });

  it('says so when the page is of a hidden feature', async () => {
    const original = globalThis.fetch;
    globalThis.fetch = vi.fn(() =>
      Promise.resolve(
        new Response(JSON.stringify({ data: { hidden: ['directory'], inherited: [] } }), {
          headers: { 'content-type': 'application/json' },
        }),
      ),
    ) as typeof fetch;

    try {
      render(TeamPageLayout, { teamId: 'page-team', activePage: 'Directory' });

      await expect.element(page.getByTestId('feature-hidden')).toBeVisible();
    } finally {
      globalThis.fetch = original;
    }
  });
});
