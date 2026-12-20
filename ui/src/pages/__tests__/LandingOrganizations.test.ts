import { describe, it, expect, vi, afterEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import Landing from '../Landing.svelte';

const flags = vi.hoisted(() => ({}) as Record<string, boolean>);

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return { ...config, AppConfig: new Proxy({ ...config.AppConfig }, { get: (t, k) => flags[k as string] ?? t[k] }) };
});

describe('Landing page organizations', () => {
  afterEach(() => Object.keys(flags).forEach(key => delete flags[key]));

  it('has a section linked from the overview that leads to the For Organizations page', async () => {
    flags.OrganizationsEnabled = true;
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    const overview = page.getByRole('region', { name: 'Every Agile Ceremony, One Arena' });
    await expect
      .element(overview.getByRole('link', { name: /People and Organizations/ }))
      .toHaveAttribute('href', '#organizations');
    await expect
      .element(page.getByRole('link', { name: 'Explore Thunderdome for Organizations' }))
      .toHaveAttribute('href', '/for-organizations');
  });

  it('leaves it out where organizations are disabled', async () => {
    flags.OrganizationsEnabled = false;
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    await expect.element(page.getByRole('heading', { name: 'Async Daily Standup', level: 3 })).toBeInTheDocument();
    expect(page.getByRole('link', { name: 'Explore Thunderdome for Organizations' }).query()).toBeNull();
    expect(page.getByRole('link', { name: /People and Organizations/ }).query()).toBeNull();
  });
});
