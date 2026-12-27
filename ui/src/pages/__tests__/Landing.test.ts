import { describe, it, expect } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import Landing from '../Landing.svelte';

describe('Landing Page', () => {
  it('should render successfully', () => {
    render(Landing, {
      xfetch: () => Promise.resolve(new Response()),
    });
  });

  it('highlights asynchronous voting', async () => {
    render(Landing, {
      xfetch: () => Promise.resolve(new Response()),
    });

    await expect.element(page.getByText('Live or asynchronous voting:')).toBeInTheDocument();
  });

  it('highlights Affinity Estimation', async () => {
    render(Landing);

    await expect.element(page.getByText('Affinity Estimation:')).toBeInTheDocument();
  });

  it('links each tool in the overview to its section', async () => {
    render(Landing, {
      xfetch: () => Promise.resolve(new Response()),
    });

    const overview = page.getByRole('region', { name: 'Every Agile Ceremony, One Arena' });
    const targets = overview
      .getByRole('link')
      .elements()
      .map(link => link.getAttribute('href'));
    expect(targets).toEqual(expect.arrayContaining(['#poker', '#retro', '#storyboard', '#checkins', '#integrations']));
    for (const target of targets) {
      expect(document.getElementById(target!.slice(1)), target!).not.toBeNull();
    }
  });
});
