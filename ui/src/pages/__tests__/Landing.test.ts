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
});
