import { afterEach, describe, it, expect } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import DailyStandupLanding from '../DailyStandupLanding.svelte';
import { user } from '../../stores';

describe('Daily standup landing page', () => {
  it('sets its own title, which names the async daily standup', async () => {
    render(DailyStandupLanding);

    await expect.poll(() => document.title).toBe('Async Daily Standup Tool | Thunderdome');
  });

  it('describes the daily standup, not check-ins', async () => {
    render(DailyStandupLanding);

    await expect
      .element(
        page.getByRole('heading', {
          level: 1,
          name: 'The Async Daily Standup That Surfaces Blockers, Not Status Updates',
        }),
      )
      .toBeInTheDocument();
    for (const name of [
      'An Async Standup Your Whole Team Can Join',
      'Surface Blockers Before They Cost a Day',
      'Park the Tangents, Keep the Standup Short',
      'Go Live When You Need to',
    ]) {
      await expect.element(page.getByRole('heading', { name })).toBeInTheDocument();
    }
  });

  it('shows what the check-in page looks like', async () => {
    render(DailyStandupLanding);

    await expect
      .element(page.getByAltText('A blocker with two teammates offering to help').first())
      .toBeInTheDocument();
    await expect
      .element(page.getByAltText('A parking lot of topics with severity, owner and days parked').first())
      .toBeInTheDocument();
    const sources = page
      .getByRole('img')
      .elements()
      .map(img => img.getAttribute('src'));
    expect(sources).toContain('/img/previews/team_blockers_20261220_light.png');
    expect(sources).toContain('/img/previews/team_standup_20261220_dark.png');
  });

  afterEach(() => user.delete());

  it('invites a visitor to sign up', async () => {
    render(DailyStandupLanding);

    await expect
      .element(page.getByRole('link', { name: 'Start Your Daily Standup' }).first())
      .toHaveAttribute('href', '/register');
  });

  it('sends a signed in person to choose a team', async () => {
    user.create({ id: 'user-1', name: 'Thor', rank: 'REGISTERED' } as any);
    render(DailyStandupLanding);

    await expect.element(page.getByRole('link', { name: 'Choose a Team' })).toHaveAttribute('href', '/teams');
    expect(page.getByRole('link', { name: 'Start Your Daily Standup' }).query()).toBeNull();
  });
});

describe('Daily standup landing page guide', () => {
  it('links to the Daily Standup guide', async () => {
    render(DailyStandupLanding);

    await expect
      .element(page.getByRole('link', { name: 'New to the daily standup? Read the guide' }))
      .toHaveAttribute('href', '/guides/daily-standup');
  });
});
