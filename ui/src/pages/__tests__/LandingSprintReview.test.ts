import { describe, it, expect, vi, afterEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import Landing from '../Landing.svelte';

const flags = vi.hoisted(() => ({}) as Record<string, boolean>);

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();
  const appConfig = { ...config.AppConfig, FeatureSprintReview: true, FeatureMCP: true, FeatureProject: true };

  return {
    ...config,
    AppConfig: new Proxy(appConfig, { get: (t, k) => flags[k as string] ?? t[k as keyof typeof t] }),
  };
});

const heading = 'Sprint Reviews That Change the Backlog';
const xfetch = () => Promise.resolve(new Response());
const overview = () => page.getByRole('region', { name: 'Every Agile Ceremony, One Arena' });

// which side the picture is on, for each feature section in the order they appear
const sides = () =>
  Array.from(document.querySelectorAll('#features ~ div section'))
    .filter(section => section.querySelector('h3') && section.querySelector('img'))
    .map(section => section.classList.contains('md:flex-row-reverse'));

describe('Landing page Sprint Reviews', () => {
  afterEach(() => {
    delete flags.FeatureSprintReview;
  });

  it('has a tool card and a section after Retrospectives that leads to its landing page', async () => {
    render(Landing, { xfetch });

    await expect
      .element(overview().getByRole('link', { name: /Sprint Reviews/ }))
      .toHaveAttribute('href', '#sprint-review');
    await expect.element(page.getByRole('heading', { name: heading })).toBeInTheDocument();
    expect(document.getElementById('retro')!.nextElementSibling!.id).toBe('sprint-review');
    await expect
      .element(page.getByRole('link', { name: 'Learn About Sprint Reviews' }))
      .toHaveAttribute('href', '/sprint-reviews');
  });

  it('says everyone moves on as items are marked as presented', async () => {
    render(Landing, { xfetch });

    await expect.element(page.getByText(/moves on as each item is marked as presented/)).toBeInTheDocument();
  });

  it('names Sprint Reviews where the ceremonies are listed', async () => {
    render(Landing, { xfetch });

    await expect.element(page.getByText(/retrospectives, Sprint Reviews, and story mapping/)).toBeInTheDocument();
    await expect.element(page.getByText(/retrospectives, Sprint Reviews, storyboards/)).toBeInTheDocument();
    await expect.element(page.getByText(/link retrospectives, Sprint Reviews and storyboards/)).toBeInTheDocument();
    await expect.poll(() => document.title).toContain('Sprint Reviews');
  });

  it('keeps the sections alternating sides', async () => {
    render(Landing, { xfetch });

    const found = sides();
    expect(found.length).toBeGreaterThan(5);
    found.forEach((reversed, index) => expect(reversed, `section ${index}`).toBe(index % 2 === 1));
  });

  it('is left out where Sprint Reviews are off, with the sections still alternating', async () => {
    flags.FeatureSprintReview = false;
    render(Landing, { xfetch });

    await expect.element(page.getByRole('heading', { name: 'Async Daily Standup' })).toBeInTheDocument();
    expect(page.getByRole('heading', { name: heading }).query()).toBeNull();
    expect(
      overview()
        .getByRole('link', { name: /Sprint Reviews/ })
        .query(),
    ).toBeNull();
    expect(document.body.textContent).not.toContain('Sprint Review');
    expect(document.title).not.toContain('Sprint Review');
    sides().forEach((reversed, index) => expect(reversed, `section ${index}`).toBe(index % 2 === 1));
  });
});
