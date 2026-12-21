import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import RoadmapShare from './RoadmapShare.svelte';

describe('sharing a roadmap an admin has locked', () => {
  it('says why, and offers no new link', async () => {
    const data = { token: '', locked: true, lockReason: 'leaked plans' };
    render(RoadmapShare, {
      roadmapPrefix: '/api/teams/1/roadmaps/r',
      xfetch: vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data }) })) as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      toggleClose: vi.fn(),
    });

    await expect.element(page.getByTestId('share-locked')).toHaveTextContent('Reason: leaked plans');
    expect(page.getByTestId('roadmap-share-create').query()).toBeNull();
  });
});
