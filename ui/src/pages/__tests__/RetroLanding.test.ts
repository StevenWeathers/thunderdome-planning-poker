import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import RetroLanding from '../retro/RetroLanding.svelte';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return { ...config, AppConfig: { ...config.AppConfig, SubscriptionsEnabled: true } };
});

describe('Retro Landing page', () => {
  it('sets its own title', async () => {
    render(RetroLanding);

    await expect.poll(() => document.title).toBe('Retrospectives | Thunderdome');
  });

  it('walks through each phase of a retrospective', async () => {
    render(RetroLanding);

    for (const name of [
      'Formats That Actually Engage',
      'Find the Themes Together',
      "Everyone's Voice Gets Heard",
      'Follow Through, Not Follow Up',
    ]) {
      await expect.element(page.getByRole('heading', { name })).toBeInTheDocument();
    }
    await expect
      .element(page.getByAltText('Retrospective feedback grouped into named themes').first())
      .toBeInTheDocument();
  });

  it('says which plans include publishing to Confluence or GitLab Wiki', async () => {
    render(RetroLanding);

    await expect
      .element(page.getByText(/publish the retro to Confluence or GitLab Wiki \(paid plans\)/))
      .toBeInTheDocument();
  });

  it('links to the Retrospectives guide', async () => {
    render(RetroLanding);

    await expect
      .element(page.getByRole('link', { name: 'New to Retrospectives? Read the guide' }))
      .toHaveAttribute('href', '/guides/retrospectives');
  });
});
