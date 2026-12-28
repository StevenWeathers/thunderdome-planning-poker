import { describe, it, expect, vi, afterEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SprintReviewLanding from '../sprintreview/SprintReviewLanding.svelte';

const flags = vi.hoisted(() => ({}) as Record<string, boolean>);

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();
  const appConfig = {
    ...config.AppConfig,
    SubscriptionsEnabled: true,
    FeatureProject: true,
    FeatureWiki: true,
    AllowGuests: true,
    AllowCsvImport: true,
    AllowJiraImport: true,
  };

  return {
    ...config,
    AppConfig: new Proxy(appConfig, { get: (t, k) => flags[k as string] ?? t[k as keyof typeof t] }),
  };
});

describe('Sprint Review Landing page', () => {
  afterEach(() => {
    for (const flag of Object.keys(flags)) {
      delete flags[flag];
    }
  });

  it('sets its own title', async () => {
    render(SprintReviewLanding);

    await expect.poll(() => document.title).toBe('Sprint Reviews | Thunderdome');
  });

  it('walks through a review from creating it to keeping its summary', async () => {
    render(SprintReviewLanding);

    for (const name of [
      'Start With What Was Finished',
      'Present It Live',
      'Turn Feedback Into Work',
      'Keep What Was Said',
    ]) {
      await expect.element(page.getByRole('heading', { name })).toBeInTheDocument();
    }
    for (const text of [
      'From a sprint:',
      'From your projects:',
      'Typed or imported:',
      'From connected tools:',
      'Join by link:',
      'Guests welcome:',
      'Live feedback:',
      'Work items:',
      'Publish to the team wiki:',
    ]) {
      await expect.element(page.getByText(text)).toBeInTheDocument();
    }
  });

  it('says how a facilitator moves everyone on, without interrupting anyone', async () => {
    render(SprintReviewLanding);

    await expect.element(page.getByText(/Mark as presented.*next item not yet shown/)).toBeInTheDocument();
    await expect.element(page.getByText(/Anyone writing a comment stays put/)).toBeInTheDocument();
  });

  it('marks what needs a paid plan', async () => {
    render(SprintReviewLanding);

    for (const text of [
      /Import issues from Jira.*\(paid plans\)/,
      /Create a Jira issue from feedback \(paid plans\)/,
      /to Confluence or GitLab Wiki as a new page \(paid plans\)/,
    ]) {
      await expect.element(page.getByRole('listitem').filter({ hasText: text })).toBeInTheDocument();
    }
  });

  it('mentions no plans where there are no subscriptions', async () => {
    flags.SubscriptionsEnabled = false;
    render(SprintReviewLanding);

    await expect.element(page.getByText('From connected tools:')).toBeInTheDocument();
    expect(document.body.textContent).not.toContain('paid plans');
  });

  it('leaves out projects, the wiki and guests where they are off', async () => {
    flags.FeatureProject = false;
    flags.FeatureWiki = false;
    flags.AllowGuests = false;
    render(SprintReviewLanding);

    await expect.element(page.getByText('Typed or imported:')).toBeInTheDocument();
    for (const text of [
      'From a sprint:',
      'From your projects:',
      'Work items:',
      'Publish to the team wiki:',
      'Guests welcome:',
    ]) {
      expect(page.getByText(text).query(), text).toBeNull();
    }
  });

  it('promises no file import where it is turned off', async () => {
    flags.AllowJiraImport = false;
    render(SprintReviewLanding);

    await expect.element(page.getByText('Typed:')).toBeInTheDocument();
    expect(document.body.textContent).not.toContain('Jira XML');
  });

  it('links to the Sprint Review guide', async () => {
    render(SprintReviewLanding);

    await expect
      .element(page.getByRole('link', { name: 'New to the Sprint Review? Read the guide' }))
      .toHaveAttribute('href', '/guides/sprint-review');
  });
});
