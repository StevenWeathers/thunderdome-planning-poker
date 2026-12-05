import { describe, it, expect } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import FeatureSection from './FeatureSection.svelte';
import { previewStamp } from './previews';

const props = {
  title: 'Find the Themes Together',
  description: 'Group related feedback.',
  features: ['<strong>Drag to group:</strong> Cluster related feedback'],
  shot: { name: 'retro_group', alt: 'Feedback grouped into themes' },
};

describe('FeatureSection', () => {
  it('shows the feature with its picture in both themes', async () => {
    render(FeatureSection, props);

    await expect.element(page.getByRole('heading', { name: 'Find the Themes Together' })).toBeInTheDocument();
    await expect.element(page.getByText('Drag to group:')).toBeInTheDocument();

    const sources = page
      .getByAltText('Feedback grouped into themes')
      .elements()
      .map(img => img.getAttribute('src'));
    expect(sources).toEqual([
      `/img/previews/retro_group_${previewStamp}_light.png`,
      `/img/previews/retro_group_${previewStamp}_dark.png`,
    ]);
  });

  it('links its badge when given somewhere to go', async () => {
    render(FeatureSection, { ...props, badge: 'Team and Organization plans', badgeHref: '/pricing' });

    await expect
      .element(page.getByRole('link', { name: 'Team and Organization plans' }))
      .toHaveAttribute('href', '/pricing');
  });

  it('shows a badge without a link as text', async () => {
    render(FeatureSection, { ...props, badge: 'New' });

    await expect.element(page.getByText('New')).toBeInTheDocument();
    expect(page.getByRole('link').query()).toBeNull();
  });
});
