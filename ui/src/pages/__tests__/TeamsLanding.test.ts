import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import TeamsLanding from '../TeamsLanding.svelte';

const flags = vi.hoisted(() => ({
  FeaturePoker: true,
  FeatureRetro: true,
  FeatureStoryboard: true,
  FeatureProject: true,
  FeatureHealthCheck: true,
  FeatureWiki: true,
  SubscriptionsEnabled: true,
}));

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return { ...config, AppConfig: new Proxy({ ...config.AppConfig }, { get: (t, k) => flags[k as string] ?? t[k] }) };
});

describe('Teams landing page', () => {
  it('sets its own title', async () => {
    render(TeamsLanding);

    await expect.poll(() => document.title).toBe('Thunderdome for Teams and Organizations | Thunderdome');
  });

  it('groups the features by what the team is trying to do', async () => {
    render(TeamsLanding);

    for (const name of [
      'Run Every Ceremony Together',
      'Stay in Sync Without Another Meeting',
      'Plan and Deliver the Work',
      'Organize the Whole Organization',
    ]) {
      await expect.element(page.getByRole('heading', { name })).toBeInTheDocument();
    }
  });

  it('invites visitors to register and to see the pricing', async () => {
    render(TeamsLanding);

    await expect.element(page.getByRole('link', { name: 'Create Your Team' })).toHaveAttribute('href', '/register');
    await expect
      .element(page.getByRole('link', { name: 'See pricing' }))
      .toHaveAttribute('href', '/subscriptions/pricing');
  });

  it('leaves out features that are not enabled', async () => {
    flags.FeatureProject = false;
    flags.FeatureHealthCheck = false;
    flags.SubscriptionsEnabled = false;
    render(TeamsLanding);

    await expect.element(page.getByRole('heading', { name: 'Organize the Whole Organization' })).toBeInTheDocument();
    await expect.element(page.getByRole('heading', { name: 'Plan and Deliver the Work' })).not.toBeInTheDocument();
    await expect.element(page.getByText(/Health checks:/)).not.toBeInTheDocument();
    await expect.element(page.getByRole('link', { name: 'See pricing' })).not.toBeInTheDocument();
  });
});
