import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import ViewStory from './ViewStory.svelte';
import Harness from './ViewStoryHarness.test.svelte';

describe('ViewStory component', () => {
  it('opens links in the description and acceptance criteria in a new tab, also after they change', async () => {
    const screen = render(ViewStory, {
      description: '<p><a href="https://example.com/shot.png">shot.png</a></p>',
      acceptanceCriteria: '<a href="https://example.com/criteria">criteria</a>',
    });

    for (const name of ['shot.png', 'criteria']) {
      const link = page.getByRole('link', { name });
      await expect.element(link).toHaveAttribute('target', '_blank');
      await expect.element(link).toHaveAttribute('rel', 'noopener noreferrer nofollow');
    }

    await screen.rerender({ description: '<a href="https://example.com/other">other</a>' });

    await expect.element(page.getByRole('link', { name: 'other' })).toHaveAttribute('target', '_blank');
  });

  it('shows the name and text beside the type, reference, link and priority', async () => {
    render(ViewStory, {
      planName: 'Login',
      planType: 'Bug',
      referenceId: 'APP-7',
      planLink: 'https://example.com/APP-7',
      priority: 2,
    });

    await expect.element(page.getByRole('heading', { name: 'Login' })).toBeVisible();
    const details = page.getByRole('complementary', { name: 'Story details' });
    await expect.element(details).toHaveTextContent('Bug');
    await expect.element(details).toHaveTextContent('APP-7');
    await expect.element(details.getByRole('link', { name: 'https://example.com/APP-7' })).toBeVisible();
  });
});

describe('ViewStory attachments', () => {
  it("lists the story's attachments where the game provides them", async () => {
    const xfetch = vi.fn().mockResolvedValue({
      json: () =>
        Promise.resolve({
          data: {
            attachments: [
              { id: '', kind: 'diagram', targetId: 'd', title: 'Wires', ownerName: '', path: '/diagrams/d' },
            ],
            restricted: 0,
          },
        }),
    });
    render(Harness, {
      attachments: {
        basePath: (storyId: string) => `/api/battles/g/plans/${storyId}`,
        canManage: false,
        version: 0,
        xfetch,
        notifications: { danger: vi.fn() },
      },
      storyId: 'story-1',
    });

    await expect.element(page.getByRole('link', { name: 'Wires' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/battles/g/plans/story-1/attachments');
  });
});
