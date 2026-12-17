import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import TeamsLanding from '../TeamsLanding.svelte';

const flags = vi.hoisted(() => ({ FeatureProject: true, SubscriptionsEnabled: true }) as Record<string, boolean>);

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return { ...config, AppConfig: new Proxy({ ...config.AppConfig }, { get: (t, k) => flags[k as string] ?? t[k] }) };
});

describe('Teams landing page', () => {
  it('sets its own title', async () => {
    render(TeamsLanding);

    await expect.poll(() => document.title).toBe('Thunderdome for Teams and Organizations | Thunderdome');
  });

  it('highlights goals, services, people and ways of working, not the ceremonies', async () => {
    render(TeamsLanding);

    for (const name of [
      'Set Goals the Whole Team Can Follow',
      'Plan the Big Bets Across Teams',
      'Know What You Run and Who Owns It',
      'Find the Right Person Fast',
      'Keep the Stand-up Short',
      'Agree How You Work Together',
      'Welcome New Teammates the Same Way Every Time',
      'Plan With the Capacity You Really Have',
    ]) {
      await expect.element(page.getByRole('heading', { name })).toBeInTheDocument();
    }
    await expect.element(page.getByText(/Poker Planning:|Retrospectives:|Story Mapping:/)).not.toBeInTheDocument();
  });

  it('says which features need a paid plan', async () => {
    render(TeamsLanding);

    await expect.element(page.getByRole('link', { name: 'Team and Organization plans' }).first()).toBeInTheDocument();
    expect(page.getByRole('link', { name: 'Team and Organization plans' }).elements()).toHaveLength(4);
  });

  it('invites visitors to register and to see the pricing', async () => {
    render(TeamsLanding);

    await expect.element(page.getByRole('link', { name: 'Create Your Team' })).toHaveAttribute('href', '/register');
    await expect
      .element(page.getByRole('link', { name: 'See pricing' }))
      .toHaveAttribute('href', '/subscriptions/pricing');
  });

  it('leaves out what the instance does not have', async () => {
    flags.FeatureProject = false;
    flags.SubscriptionsEnabled = false;
    render(TeamsLanding);

    await expect.element(page.getByRole('heading', { name: 'Find the Right Person Fast' })).toBeInTheDocument();
    await expect
      .element(page.getByRole('heading', { name: 'Plan With the Capacity You Really Have' }))
      .not.toBeInTheDocument();
    await expect.element(page.getByRole('link', { name: 'See pricing' })).not.toBeInTheDocument();
    await expect.element(page.getByText('Team and Organization plans')).not.toBeInTheDocument();
  });
});
