import { afterEach, describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import IntegrationsSection from './IntegrationsSection.svelte';

const config = vi.hoisted(() => ({ subscriptions: false }));

vi.mock('../../config', async importOriginal => {
  const original = await importOriginal<typeof import('../../config')>();

  return {
    ...original,
    AppConfig: {
      ...original.AppConfig,
      get SubscriptionsEnabled() {
        return config.subscriptions;
      },
    },
  };
});

const props = {
  title: 'Work Where Your Backlog Lives',
  description: 'Connect the tools your team already uses.',
  tools: ['Jira', 'GitHub'],
  features: ['<strong>Import issues</strong> into a game'],
  shot: { name: 'poker_import', alt: 'Choosing where to import stories from' },
};

describe('IntegrationsSection', () => {
  afterEach(() => {
    config.subscriptions = false;
  });

  it('names the connected tools', async () => {
    render(IntegrationsSection, props);

    await expect.element(page.getByRole('region', { name: 'Work Where Your Backlog Lives' })).toBeInTheDocument();
    const tools = page.getByRole('list', { name: 'Connected tools' }).getByRole('listitem');
    expect(tools.elements().map(tool => tool.textContent)).toEqual(['Jira', 'GitHub']);
  });

  it('points to pricing when subscriptions are on', async () => {
    config.subscriptions = true;
    render(IntegrationsSection, props);

    await expect.element(page.getByRole('link', { name: 'Included with every paid plan' })).toBeInTheDocument();
  });

  it('has no plan note on an instance without subscriptions', async () => {
    render(IntegrationsSection, props);

    await expect.element(page.getByText('Jira')).toBeInTheDocument();
    expect(page.getByRole('link', { name: 'Included with every paid plan' }).query()).toBeNull();
  });
});
