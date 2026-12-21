import { describe, expect, it, vi, beforeEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import OpenSource from '../OpenSource.svelte';

const flags = vi.hoisted(() => ({}) as Record<string, boolean>);

vi.mock('../../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../../config')>();

  return { ...config, AppConfig: new Proxy({ ...config.AppConfig }, { get: (t, k) => flags[k as string] ?? t[k] }) };
});

describe('Open source page', () => {
  beforeEach(() => {
    vi.spyOn(window, 'fetch').mockResolvedValue(new Response(''));
  });

  it('links to the self-hosting page where there are subscriptions', async () => {
    flags.SubscriptionsEnabled = true;
    render(OpenSource);

    await expect
      .element(page.getByRole('link', { name: 'Explore self-hosting' }))
      .toHaveAttribute('href', '/self-hosting');
  });

  it('has no such link where there are none', async () => {
    flags.SubscriptionsEnabled = false;
    render(OpenSource);

    await expect.element(page.getByRole('heading', { level: 1 })).toBeInTheDocument();
    await expect.element(page.getByRole('link', { name: 'Explore self-hosting' })).not.toBeInTheDocument();
  });
});
