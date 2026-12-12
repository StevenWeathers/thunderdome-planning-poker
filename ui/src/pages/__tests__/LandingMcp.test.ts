import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import Landing from '../Landing.svelte';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return {
    ...config,
    AppConfig: { ...config.AppConfig, FeatureMCP: true, SubscriptionsEnabled: true },
  };
});

describe('Landing page AI agents', () => {
  it('presents the feature, that people keep the ceremonies, and which plans include it', async () => {
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    await expect
      .element(page.getByRole('heading', { name: 'Your AI Tools, Connected the Safe Way' }))
      .toBeInTheDocument();
    await expect.element(page.getByText('Hands off the ceremonies:')).toBeInTheDocument();
    await expect.element(page.getByRole('link', { name: 'Included in every paid plan' })).toBeInTheDocument();
  });

  it('links the overview to the section', async () => {
    render(Landing, { xfetch: () => Promise.resolve(new Response()) });

    const overview = page.getByRole('region', { name: 'Every Agile Ceremony, One Arena' });
    await expect.element(overview.getByRole('link', { name: /AI Agents/ })).toHaveAttribute('href', '#mcp');
    expect(document.getElementById('mcp')).not.toBeNull();
  });
});
