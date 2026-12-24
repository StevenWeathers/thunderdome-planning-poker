import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import GlobalFooter from './GlobalFooter.svelte';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const flags = vi.hoisted(() => ({}) as Record<string, boolean>);

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return { ...config, AppConfig: new Proxy({ ...config.AppConfig }, { get: (t, k) => flags[k as string] ?? t[k] }) };
});

describe('GlobalFooter', () => {
  afterEach(() => delete flags.SubscriptionsEnabled);

  it('attributes the Planning Poker trademark', async () => {
    render(GlobalFooter);

    await expect
      .element(page.getByText('Planning Poker® is a registered trademark of Mountain Goat Software, LLC.'))
      .toBeInTheDocument();
  });

  it('links to the blog', async () => {
    render(GlobalFooter);

    await expect
      .element(page.getByRole('link', { name: 'Blog' }))
      .toHaveAttribute('href', 'https://blog.thunderdome.dev');
  });

  it('lists under Learn the user guide and each guide category that has a guide', async () => {
    render(GlobalFooter);

    const learn = page.getByRole('navigation', { name: 'Learn' });
    await expect.element(learn.getByRole('link', { name: 'User Guide' })).toBeInTheDocument();
    await expect
      .element(learn.getByRole('link', { name: 'Agile Ceremonies' }))
      .toHaveAttribute('href', '/guides/agile-ceremonies');
    await expect
      .element(learn.getByRole('link', { name: 'Ways of Working' }))
      .toHaveAttribute('href', '/guides/ways-of-working');
    await expect
      .element(learn.getByRole('link', { name: 'Project Management' }))
      .toHaveAttribute('href', '/guides/project-management');
    await expect
      .element(learn.getByRole('link', { name: 'Feedback and Growth' }))
      .toHaveAttribute('href', '/guides/feedback-and-growth');
    expect(learn.getByRole('link').elements()).toHaveLength(5);
    expect(page.getByRole('link', { name: 'Agile Guides' }).query()).toBeNull();
  });

  it('links to the self-hosting page only where there are subscriptions', async () => {
    flags.SubscriptionsEnabled = true;
    const subscribed = render(GlobalFooter);

    await expect.element(page.getByRole('link', { name: 'Self-Hosting' })).toHaveAttribute('href', '/self-hosting');
    subscribed.unmount();

    flags.SubscriptionsEnabled = false;
    render(GlobalFooter);

    await expect.element(page.getByRole('link', { name: 'Self-Hosting' })).not.toBeInTheDocument();
  });

  it('offers language and theme to visitors without a session', async () => {
    user.delete();
    render(GlobalFooter);

    await expect.element(page.getByRole('button', { name: 'Locale' })).toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Theme' })).toBeInTheDocument();
  });

  it('leaves language and theme to the profile of a signed in user', async () => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as SessionUser);
    render(GlobalFooter);

    expect(page.getByTestId('footer-preferences').query()).toBeNull();
    user.delete();
  });
});
